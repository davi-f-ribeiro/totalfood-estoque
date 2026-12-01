"""Source-level safety guards for the manual queue protocol.

These are not a substitute for compiling against ESP32 core 3.0.5 or for
printing a real label on the Zebra ZD220.
"""
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
INO = (ROOT / "etiqueta_zd220" / "etiqueta_zd220.ino").read_text(encoding="utf-8")
WORKER = (ROOT / "etiqueta_zd220" / "wms_queue.cpp").read_text(encoding="utf-8")
CA = (ROOT / "etiqueta_zd220" / "wms_ca.h").read_text(encoding="utf-8")
SERVER = (ROOT.parents[0] / "cmd" / "server" / "print_queue.go").read_text(encoding="utf-8")


def function_section(source, marker, next_marker):
    first = source.index(marker)
    last = source.index(next_marker, first + len(marker))
    return source[first:last]


class ManualQueueSafetyContract(unittest.TestCase):
    # Decisão do produto (15/11/2026): o ESP fica numa rede interna fechada; buscar
    # a fila só imprime o que usuários autenticados já lançaram no WMS. A fila
    # fica numa aba própria (/fila) para ninguém apertar sem querer, e tudo que
    # altera o equipamento continua exigindo a senha de administrador.
    def test_queue_trigger_is_open_and_on_its_own_tab(self):
        handler = function_section(INO, "static void handleQueuePull() {", "static void setupWeb()")
        self.assertNotIn("requireAuth()", handler[:handler.index("wmsQueueStart")])
        self.assertIn('server.on("/api/queue/pull", HTTP_POST, handleQueuePull)', INO)
        self.assertIn('server.on("/fila",          HTTP_GET,  handleQueuePg)', INO)
        pages = (ROOT / "etiqueta_zd220" / "web_pages.h").read_text(encoding="utf-8")
        index = pages[pages.index("static const char PAGE_INDEX_A[]"):pages.index("static const char PAGE_QUEUE_A[]")]
        queue = pages[pages.index("static const char PAGE_QUEUE_A[]"):pages.index("static const char PAGE_CONFIG_A[]")]
        self.assertNotIn("wmsPull", index, "o botão da fila não pode ficar na página de impressão manual")
        self.assertIn('id="wmsPull"', queue)
        self.assertIn('href="/fila" aria-current="page"', queue)

    def test_queue_status_is_open(self):
        handler = function_section(INO, "static void handleQueueStatus() {", "static void handleQueuePull()")
        self.assertNotIn("requireAuth()", handler)

    def test_equipment_changes_still_require_admin(self):
        for marker, end in [
            ("static void handleConfigPg()", "\n"),
            ("static void handleTplPg()", "\n"),
            ("static void handleUpdatePg()", "\n"),
        ]:
            line = INO[INO.index(marker):INO.index(end, INO.index(marker))]
            self.assertIn("requireAuth()", line, marker)
        for marker, nxt in [
            ("static void handleQueueDiscard() {", "static void setupWeb()"),
            ("static void handleSetConfig() {", "static void "),
            ("static void handleGetConfig() {", "static void "),
        ]:
            start = INO.index(marker)
            body = INO[start:INO.index(nxt, start + len(marker))]
            self.assertIn("requireAuth()", body, marker)

    def test_no_automatic_render_polling(self):
        loop = INO[INO.index("void loop() {"):]
        self.assertNotIn("wmsQueueStart(", loop)
        self.assertNotIn("http.POST(", loop)
        self.assertIn("xTaskCreatePinnedToCore(queueWorker", WORKER)

    def test_https_certificate_verification(self):
        self.assertIn("client.setCACert(WMS_ROOT_CA)", WORKER)
        self.assertNotIn("setInsecure(", WORKER)
        self.assertIn('baseURL.startsWith("https://")', WORKER)

    def test_read_only_warmup_precedes_claim_and_fits_core_timeout(self):
        config = function_section(WORKER, "static void configureHTTP", "static bool warmUpWMS")
        timeout = config.split("http.setTimeout(", 1)[1].split(")", 1)[0]
        self.assertLessEqual(int(timeout), 65535)
        warmup = function_section(WORKER, "static bool warmUpWMS", "static int sendResult")
        self.assertIn('url+"/health"', warmup)
        self.assertIn("http.GET()", warmup)
        self.assertNotIn("http.POST(", warmup)
        worker = function_section(WORKER, "static void queueWorker", "bool wmsQueueStart")
        self.assertLess(worker.index("warmUpWMS(cloudURL,why)"), worker.index("/api/print/jobs/claim"))

    def test_persist_before_usb_and_reconcile_after_reboot(self):
        self.assertIn('prefs.putString("state","CLAIMED")', WORKER)
        self.assertLess(WORKER.index('prefs.putString("state","CLAIMED")'), WORKER.index("usbPrinterSend((const uint8_t*)zpl"))
        self.assertIn('state=="CLAIMED"?"UNCERTAIN":state', WORKER)
        self.assertIn('String outcome=sent?"SENT":(attempted?"UNCERTAIN":"FAILED")', WORKER)
        self.assertIn("if(!finishPending(prefs))", WORKER)
        self.assertIn("if(previous==\"CLAIMED\"||previous==\"UNCERTAIN\")", WORKER)

    def test_server_requires_explicit_retry_and_accepts_late_ack(self):
        self.assertIn("FOR UPDATE SKIP LOCKED", SERVER)
        self.assertIn("interval '5 minutes'", SERVER)
        self.assertIn('status IN (\'CLAIMED\',\'UNCERTAIN\') OR status=$1', SERVER)
        self.assertIn("claim_token_hash=NULL", SERVER)
        self.assertIn('status IN (\'UNCERTAIN\',\'FAILED\')', SERVER)
        self.assertIn('/api/print/jobs/{id}/uncertain', SERVER)

    def test_pending_confirmation_cleared_only_on_success_or_final_answer(self):
        final = function_section(WORKER, "static bool finalAnswer", "static void clearPending")
        self.assertIn("return code==400||code==401||code==409;", final)
        finish = function_section(WORKER, "static bool finishPending", "static void queueWorker")
        after_send = finish[finish.index("int code=sendResult("):]
        self.assertIn("if(code==200){clearPending(prefs);return true;}", after_send)
        final_branch_end = after_send.index("if(finalAnswer(code)){")
        retry_tail = after_send[after_send.index("}", after_send.index("return false;", final_branch_end)) + 1:]
        # Network errors, 5xx, 403 and 429 must keep the record for another try.
        self.assertNotIn("clearPending", retry_tail)
        self.assertIn("return false;", retry_tail)

    def test_unconfirmable_local_record_does_not_block_forever(self):
        finish = function_section(WORKER, "static bool finishPending", "static void queueWorker")
        invalid = finish[:finish.index("int code=sendResult(")]
        self.assertIn("claim.length()<32", invalid)
        self.assertIn("clearPending(prefs);", invalid)

    def test_discard_is_authenticated_and_never_runs_with_the_worker(self):
        handler = function_section(INO, "static void handleQueueDiscard() {", "static void setupWeb()")
        self.assertLess(handler.index("if (!requireAuth()) return;"), handler.index("wmsQueueDiscardPending"))
        self.assertLess(handler.index("wmsQueueBusy()"), handler.index("wmsQueueDiscardPending"))
        self.assertIn('server.on("/api/queue/discard", HTTP_POST, handleQueueDiscard)', INO)
        discard = function_section(WORKER, "int wmsQueueDiscardPending()", "bool wmsQueueStart")
        self.assertIn("if(queueActive)return -1;", discard)
        self.assertIn('prefs.begin("wms-ack",false)', discard)

    def test_server_answers_401_only_for_unknown_or_revoked_device(self):
        auth = function_section(SERVER, "func (a *app) requirePrinter", "func printerID")
        self.assertLess(auth.index("errors.Is(err, sql.ErrNoRows)"), auth.index("writeJSONError(w, 401, \"Impressora não autorizada.\")\n\t\t\treturn\n\t\t}\n\t\tif err != nil"))
        self.assertIn("writeJSONError(w, 503,", auth)

    def test_trusts_every_root_render_issues_from(self):
        # Render alternates Let's Encrypt and Google Trust Services (WR1 and WE1).
        for root in ("ISRG Root X1", "ISRG Root X2", "GTS Root R1", "GTS Root R4"):
            self.assertIn(root, CA)
        self.assertGreaterEqual(CA.count("-----BEGIN CERTIFICATE-----"), 5)

    def test_failure_message_names_the_cause(self):
        worker = function_section(WORKER, "static void queueWorker", "bool wmsQueueStart")
        self.assertIn("TotalFood sem resposta (\"+why+\")", worker)
        failure = function_section(WORKER, "static String requestFailure", "static bool warmUpWMS")
        self.assertIn("client.lastError(", failure)
        self.assertIn("HTTPClient::errorToString(", failure)


TEMPLATES = (ROOT / "etiqueta_zd220" / "default_template.h").read_text(encoding="utf-8")
PAGES = (ROOT / "etiqueta_zd220" / "web_pages.h").read_text(encoding="utf-8")


class LabelFormContract(unittest.TestCase):
    # Últimos valores do formulário ficam no navegador, não na flash do ESP.
    def test_last_values_are_not_persisted_on_the_esp(self):
        self.assertNotIn("saveLast(", INO)
        self.assertNotIn("loadLast(", INO)
        self.assertNotIn("__copias", INO)
        handler = function_section(INO, "static void handleFields() {", "static void handlePrint() {")
        self.assertNotIn('"v"', handler)
        self.assertIn("localStorage.setItem(campoKey(t)", PAGES)
        self.assertIn("lerCampos(tipo)", PAGES)

    # Validade anterior à manipulação: a tela impede e o firmware recusa de novo.
    def test_validade_before_manipulacao_is_blocked_in_form_and_firmware(self):
        handler = function_section(INO, "static void handlePrint() {", "// ZPL bruto via HTTP")
        self.assertIn("if (dm && dv && dv < dm)", handler)
        self.assertLess(handler.index("dv < dm"), handler.index("wmsQueueBusy()"))
        self.assertIn("A validade não pode ser anterior à data de manipulação.", handler)
        self.assertIn("m.value&&v.value&&v.value<m.value", PAGES)
        self.assertIn("v.min=m.value", PAGES)

    # Peso dividido: uma etiqueta por unidade, numeradas "1 de N", resto na última.
    def test_weight_split_numbers_each_label_and_keeps_the_remainder_on_the_last(self):
        split = function_section(INO, "static bool splitWeight(", "// --- API de impressão ---")
        self.assertIn("long long base = total / n;", split)
        self.assertIn("(k < n) ? base : total - base * (n - 1)", split)
        handler = function_section(INO, "static void handlePrint() {", "// ZPL bruto via HTTP")
        self.assertIn('v["etiqueta_seq"] = String(k + 1) + " de " + String(copies);', handler)
        self.assertIn("renderLabel(lt.tpl, v, 1)", handler)
        self.assertIn("sendMsg(400, false, \"Não consegui dividir o peso", handler)

    def test_sequence_field_is_computed_and_present_in_both_templates(self):
        self.assertIn('n == "etiqueta_seq"', INO)
        self.assertEqual(TEMPLATES.count("%etiqueta_seq%"), 2)

    # Com uma etiqueta só, a opção de dividir some e o peso sai inteiro, sem "1 de 1".
    def test_split_option_only_offered_for_more_than_one_label(self):
        self.assertIn('id="dividirBox" hidden', PAGES)
        self.assertIn("(parseInt($('copias').value,10)||1)<2", PAGES)
        handler = function_section(INO, "static void handlePrint() {", "// ZPL bruto via HTTP")
        self.assertIn("server.arg(\"dividir\") == \"1\" && copies > 1", handler)

    def test_firmware_version_bumped_for_this_change(self):
        self.assertIn('#define FW_VERSION    "1.8.0"', INO)


if __name__ == "__main__":
    unittest.main()

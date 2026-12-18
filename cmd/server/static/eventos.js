(() => {
  'use strict';
  const $ = (id) => document.getElementById(id);
  const el = (tag, text) => {
    const n = document.createElement(tag);
    if (text !== undefined) n.textContent = text;
    return n;
  };
  const status = (s) => {
    $('evStatus').textContent = s;
  };
  const post = (url, body, method = 'POST') => api(url, { method, body: JSON.stringify(body) });
  const num = (v) => (v === '' ? null : Number(v));
  const date = (v) => (v ? new Date(v + '-03:00').toISOString() : undefined);
  const local = (v) => (v ? new Date(new Date(v).getTime() - 3 * 3600000).toISOString().slice(0, 16) : '');
  const code = (id) => 'PE-' + String(id).padStart(6, '0');
  const busy = async (form, fn) => {
    if (form.dataset.busy || $('evEvent')?.disabled) return;
    form.dataset.busy = '1';
    if ($('evEvent')) $('evEvent').disabled = true;
    const buttons = [...form.querySelectorAll('button[type=submit],button:not([type])')];
    buttons.forEach((b) => (b.disabled = true));
    feedback(form.id, 'Processando…', '');
    try {
      await fn();
    } catch (e) {
      feedback(form.id, e.message || 'Não foi possível concluir.', 'error');
    } finally {
      delete form.dataset.busy;
      if ($('evEvent')) $('evEvent').disabled = false;
      buttons.forEach((b) => (b.disabled = false));
    }
  };
  function lookup(input, box, hidden, items, select) {
    const fold = (v) =>
      v
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase()
        .trim();
    function show() {
      box.replaceChildren();
      const matches = items()
        .filter((x) => fold(x.name).includes(fold(input.value)))
        .slice(0, 25);
      for (const x of matches) {
        const b = el('button', x.name);
        b.type = 'button';
        b.className = 'secondary';
        b.onclick = () => {
          input.value = x.name;
          hidden.value = x.id;
          box.hidden = true;
          select(x);
        };
        box.append(b);
      }
      if (!matches.length) box.append(el('p', 'Nenhum produto encontrado.'));
      box.hidden = false;
    }
    input.oninput = () => {
      hidden.value = '';
      show();
    };
    input.onfocus = show;
    input.onkeydown = (e) => {
      if (e.key === 'Escape') box.hidden = true;
      if (e.key === 'Enter' && !box.hidden) {
        e.preventDefault();
        box.querySelector('button')?.click();
      }
    };
    input.form.addEventListener('reset', () => {
      box.hidden = true;
      hidden.value = '';
      input.readOnly = false;
    });
  }
  const feedback = (id, msg, type = 'ok') => setFeedback($(id + 'Feedback'), type, msg);
  const pending = new Map();
  async function send(key, url, body) {
    const signature = JSON.stringify([url, body]);
    let item = pending.get(key);
    if (!item || item.signature !== signature) {
      item = { signature, body: { ...body, operation_id: newOperationID() } };
      pending.set(key, item);
    }
    try {
      const result = await post(url, item.body);
      pending.delete(key);
      return result;
    } catch (e) {
      if (e.status >= 400 && e.status < 500) pending.delete(key);
      throw e;
    }
  }
  function line(parent, txt, action, label) {
    const row = el('div');
    row.className = 'ev-line';
    row.append(el('span', txt));
    if (action) {
      const b = el('button', label || 'Abrir');
      b.type = 'button';
      b.className = 'secondary';
      b.addEventListener('click', () => Promise.resolve(action()).catch((e) => status(e.message)));
      row.append(b);
    }
    parent.append(row);
    return row;
  }
  function option(select, id, name) {
    const o = el('option', name);
    o.value = id;
    select.append(o);
  }
  function table(parent, headers, rows) {
    const t = el('table');
    t.className = 'ev-table';
    const head = el('thead'),
      hr = el('tr');
    headers.forEach((h) => hr.append(el('th', h)));
    head.append(hr);
    t.append(head);
    const body = el('tbody');
    rows.forEach((row) => {
      const tr = el('tr');
      row.forEach((v, i) => {
        const td = el('td', v == null ? '—' : String(v));
        td.dataset.label = headers[i];
        tr.append(td);
      });
      body.append(tr);
    });
    t.append(body);
    parent.replaceChildren(t);
  }
  if ($('evEvent')) {
    let products = [],
      codes = [];
    const details = new Map();
    async function options() {
      const o = await api('/api/packed-portions/options');
      const ev = $('evEvent'),
        old = ev.value;
      ev.replaceChildren();
      option(ev, '', 'Escolha o evento');
      o.events.forEach((e) => option(ev, e.id, e.name));
      if (old) ev.value = old;
      products = o.products;
      if ($('evProduct')) {
        lookup(
          $('evSearch'),
          $('evLookup'),
          $('evProduct'),
          () => products.map((p) => ({ ...p, id: p.sku_id })),
          () => {
            $('evPortions').replaceChildren();
            portions();
          },
        );
        portions();
      }
    }
    function total() {
      const values = [...document.querySelectorAll('[data-units]')].map((x) =>
        Number(x.value.replace(',', '.')),
      );
      $('evTotal').textContent =
        values.length +
        ' porções · ' +
        values.reduce((a, b) => a + b, 0).toLocaleString('pt-BR', { maximumFractionDigits: 3 }) +
        ' unidades';
    }
    function portions() {
      if (!$('evPortions')) return;
      const target = $('evPortions'),
        previous = [...target.querySelectorAll('[data-units]')].map((n) => n.value),
        weights = [...target.querySelectorAll('[data-weight]')].map((n) => n.value);
      const p = products.find((p) => String(p.sku_id) === $('evProduct').value);
      const n = Math.min(1000, Math.max(1, Number($('evCount').value) || 1));
      target.replaceChildren();
      for (let i = 0; i < n; i++) {
        const row = el('div');
        row.className = 'ev-grid';
        const l = el('label', 'Porção ' + (i + 1) + ' · unidades'),
          v = el('input');
        v.required = true;
        v.inputMode = 'decimal';
        v.dataset.units = '1';
        v.value = previous[i] ?? (p ? String(Number(p.units)).replace('.', ',') : '');
        v.oninput = total;
        l.append(v);
        row.append(l);
        if ($('evMode').value === 'INDIVIDUAL') {
          const w = el('label', 'Peso bruto (g)'),
            x = el('input');
          x.type = 'number';
          x.min = 1;
          x.required = true;
          x.dataset.weight = '1';
          x.value = weights[i] || '';
          w.append(x);
          row.append(w);
        }
        target.append(row);
      }
      $('evGroups').hidden = $('evMode').value !== 'GRUPO';
      if (!$('evGroupRows').children.length) addGroup();
      total();
    }
    function addGroup() {
      const row = el('div');
      row.className = 'ev-grid';
      for (const [key, label] of [
        ['count', 'Porções'],
        ['gross', 'Peso bruto total (g)'],
      ]) {
        const l = el('label', label),
          x = el('input');
        x.type = 'number';
        x.min = 1;
        x.dataset[key] = '1';
        l.append(x);
        row.append(l);
      }
      const b = el('button', 'Remover grupo');
      b.type = 'button';
      b.className = 'secondary';
      b.onclick = () => row.remove();
      row.append(b);
      $('evGroupRows').append(row);
    }
    function showCodes() {
      $('evCodes').replaceChildren();
      codes.forEach((c) =>
        line(
          $('evCodes'),
          [c, details.get(c)?.product, states[details.get(c)?.status]].filter(Boolean).join(' · '),
          () => {
            codes = codes.filter((x) => x !== c);
            showCodes();
          },
          'Remover',
        ),
      );
    }
    const states = {
      NA_CAMARA: 'Na câmara',
      EM_EVENTO: 'No evento',
      SERVIDA: 'Servida',
      DESCARTADA: 'Descartada',
    };
    async function addCode(raw) {
      const m = /^PE-0*([1-9][0-9]*)$/i.exec(raw.trim());
      const tell = (msg, error = false) => {
        feedback('evScan', msg, error ? 'error' : 'ok');
        $('scanStatus').textContent = msg;
      };
      if (!m) {
        tell('Código inválido. Use PE-000123.', true);
        return false;
      }
      const c = code(m[1]),
        event = $('evEvent').value;
      if (!event) {
        tell('Escolha o evento.', true);
        return false;
      }
      if (codes.includes(c)) {
        tell(c + ' já adicionado.');
        $('evCode').value = '';
        return true;
      }
      if (codes.length >= 100) {
        tell('Confirme as 100 porções antes de continuar.', true);
        return false;
      }
      try {
        const x = await api('/api/packed-portions/' + m[1]);
        if (event !== $('evEvent').value) return false;
        if (!x || String(x.event_id) !== event) {
          tell(x ? 'Porção de outro evento.' : 'Porção não encontrada.', true);
          return false;
        }
        details.set(c, x);
        if (!codes.includes(c)) codes.push(c);
        showCodes();
        $('evCode').value = '';
        tell(
          [
            c,
            x.product,
            states[x.status],
            x.units + ' UN',
            x.regeneration,
            x.allergens && 'Alergênicos: ' + x.allergens,
            codes.length + ' na lista',
          ]
            .filter(Boolean)
            .join(' · '),
        );
        return true;
      } catch (e) {
        tell(e.message, true);
        return false;
      }
    }
    let version = 0;
    async function refresh() {
      const event = $('evEvent').value,
        token = ++version,
        target = $('evSituation'),
        d = $('evDetail'),
        q = $('evQueue');
      if (!event) {
        target.replaceChildren();
        d.replaceChildren();
        q?.replaceChildren();
        return;
      }
      const [groups, rows, jobs] = await Promise.all([
        api('/api/packed-portions/situation?event_id=' + event),
        api('/api/packed-portions?event_id=' + event),
        q ? api('/api/print/jobs') : null,
      ]);
      if (token !== version) return;
      table(
        target,
        ['Produto', 'Na câmara', 'No evento', 'Servidas', 'Descartadas', 'Próxima validade'],
        groups.map((x) => [x.product, x.camera, x.event, x.served, x.discarded, x.validity || '—']),
      );
      if (!groups.length) target.replaceChildren(el('p', 'Nenhuma porção neste evento.'));
      d.replaceChildren();
      rows.forEach((p) =>
        line(
          d,
          code(p.id) + ' · ' + p.product + ' · ' + states[p.status] + ' · ' + p.units + ' UN',
          () => {
            tab('scan');
            return addCode(code(p.id));
          },
          'Ler',
        ),
      );
      if (rows.length === 1000)
        d.append(el('p', 'Exibindo as últimas 1.000 porções. O resumo inclui todas.'));
      if (q) {
        q.replaceChildren();
        const ids = new Set(rows.map((x) => x.id));
        const labels = {
          PENDING: 'Pendente',
          SENT: 'Enviada',
          CLAIMED: 'Em impressão',
          FAILED: 'Falha',
          UNCERTAIN: 'Sem confirmação',
          CANCELLED: 'Cancelada',
        };
        jobs.jobs
          .filter((j) => ids.has(j.packed_portion_id))
          .forEach(
            (j) =>
              (line(
                q,
                j.portion_code + ' · ' + (labels[j.status] || j.status),
                ['FAILED', 'UNCERTAIN'].includes(j.status)
                  ? async () => {
                      await post('/api/print/jobs/' + j.id + '/retry', {});
                      await refresh();
                    }
                  : null,
                'Reenviar',
              ).className = 'crate-job'),
          );
        if (!q.children.length) q.append(el('p', 'Nenhuma etiqueta recente.'));
      }
    }
    function tab(name) {
      if (name !== 'scan' && !$('scanner').hidden) stopScanner();
      document.querySelectorAll('[data-tab]').forEach((b) => {
        b.classList.toggle('secondary', b.dataset.tab !== name);
        b.setAttribute('aria-pressed', String(b.dataset.tab === name));
      });
      document.querySelectorAll('[data-pane]').forEach((p) => (p.hidden = p.dataset.pane !== name));
      if (name === 'situation') refresh().catch((e) => status(e.message));
    }
    document.querySelectorAll('[data-tab]').forEach((b) => (b.onclick = () => tab(b.dataset.tab)));
    tab('situation');
    $('evEvent').onchange = () => {
      codes = [];
      details.clear();
      $('evAction').value = '';
      $('evAction').onchange();
      showCodes();
      $('evCode').value = '';
      $('evSeal').checked = false;
      $('evResults').replaceChildren();
      $('evSituation').replaceChildren();
      $('evDetail').replaceChildren();
      $('evQueue')?.replaceChildren();
      status('');
      feedback('evScan', '');
      feedback('evProduce', '');
      refresh().catch((e) => status(e.message));
    };
    $('evRefresh').onclick = () => refresh().catch((e) => status(e.message));
    if ($('evProduce')) {
      ['evCount', 'evMode', 'evProduct'].forEach(
        (id) =>
          ($(id).onchange = () => {
            if (id === 'evProduct') $('evPortions').replaceChildren();
            portions();
          }),
      );
      $('evAddGroup').onclick = addGroup;
      $('evProduce').onsubmit = (e) => {
        e.preventDefault();
        busy(e.currentTarget, async () => {
          if (!$('evEvent').value) throw Error('Escolha o evento.');
          if (!$('evProduct').value) throw Error('Escolha o produto na lista.');
          const mode = $('evMode').value;
          const weights = [...document.querySelectorAll('[data-weight]')];
          const body = {
            event_id: Number($('evEvent').value),
            sku_id: Number($('evProduct').value),
            storage: $('evStorage').value,
            produced_at: date($('evDate').value),
            chill_end_at: date($('evChill').value),
            cook_end_temp_c: num($('evTemp').value),
            weight_mode: mode,
            portions: [...document.querySelectorAll('[data-units]')].map((n, i) => ({
              units: n.value.replace(',', '.'),
              ...(mode === 'INDIVIDUAL' ? { gross_weight_g: Number(weights[i].value) } : {}),
            })),
            groups:
              mode === 'GRUPO'
                ? [...$('evGroupRows').children].map((r) => ({
                    package_count: Number(r.querySelector('[data-count]').value),
                    gross_total_g: Number(r.querySelector('[data-gross]').value),
                  }))
                : [],
          };
          const res = await send('produce', '/api/packed-portions/produce', body);
          feedback(
            'evProduce',
            'Produção registrada: ' +
              res.portion_ids.map(code).join(', ') +
              (res.warnings?.length ? ' · ' + res.warnings.join(' · ') : ''),
          );
          await refresh().catch(() => status('Registro salvo. Atualize a situação.'));
        });
      };
    }
    $('evAddCode').onclick = () => addCode($('evCode').value);
    $('evCode').onkeydown = (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        addCode(e.currentTarget.value);
      }
    };
    $('evCamera').onclick = () => {
      if (!$('evEvent').value) return feedback('evScan', 'Escolha o evento.', 'error');
      startScan({
        area: $('scanner'),
        video: $('scanner-video'),
        st: $('scanStatus'),
        onCode: addCode,
        formats: qrFormats,
        continuous: true,
      });
    };
    $('scanCancel').onclick = () => stopScanner();
    window.addEventListener('pagehide', () => stopScanner());
    $('evAction').onchange = () => {
      $('evSeal').checked = false;
      $('evReason').value = '';
      $('evReason').required = $('evAction').value === 'discard';
      $('evSealRow').hidden = $('evAction').value !== 'return';
      $('evReasonRow').hidden = $('evAction').value !== 'discard';
    };
    $('evAction').onchange();
    $('evScan').onsubmit = (e) => {
      e.preventDefault();
      busy(e.currentTarget, async () => {
        if ($('evCode').value.trim() && !(await addCode($('evCode').value))) return;
        const event_id = Number($('evEvent').value);
        if (!event_id) throw Error('Escolha o evento.');
        if (!codes.length) throw Error('Adicione pelo menos um código.');
        const act = $('evAction').value;
        if (!act) throw Error('Escolha a operação.');
        const result = [];
        result.push(
          ...(await send('scan', '/api/packed-portions/' + act, {
            event_id,
            codes,
            sealed_not_heated: $('evSeal').checked,
            reason: act === 'discard' ? $('evReason').value : '',
          })),
        );
        $('evResults').replaceChildren();
        result.forEach((r) => line($('evResults'), r.code + ' · ' + (r.ok ? 'Confirmada' : r.message)));
        codes = codes.filter((c) => !result.some((r) => r.code === c && r.ok));
        showCodes();
        $('evSeal').checked = false;
        if (act === 'discard') $('evReason').value = '';
        feedback(
          'evScan',
          result.filter((x) => x.ok).length + ' de ' + result.length + ' confirmadas.',
          result.every((x) => x.ok) ? 'ok' : 'error',
        );
        await refresh().catch(() => status('Registro salvo. Atualize a situação.'));
      });
    };
    options().catch((e) => status(e.message));
  }
  if ($('evAdminEvents')) {
    let summary = null,
      available = [];
    const eventForm = $('evAdminEvent'),
      productForm = $('evAdminProduct');
    if (productForm)
      lookup(
        $('evItemSearch'),
        $('evItemLookup'),
        productForm.elements.item_id,
        () => available,
        () => {},
      );
    function fill(form, data) {
      if (!form) return;
      if (form === productForm) {
        $('evItemSearch').value = data.name;
        $('evItemSearch').readOnly = true;
        $('evItemLookup').hidden = true;
      }
      for (const [k, v] of Object.entries(data)) {
        const n = form.elements.namedItem(k);
        if (n) n.value = v ?? '';
      }
    }
    async function showSummary(id) {
      summary = await api('/api/events/' + id + '/summary');
      const target = $('evSummary');
      target.replaceChildren(el('h3', 'Fechamento'));
      for (const [title, rows] of [
        ['Operações', summary.operations],
        ['Sobras', summary.remaining],
      ]) {
        target.append(el('h4', title));
        const block = el('div');
        target.append(block);
        table(
          block,
          ['Produto', 'Operação / situação', 'Motivo', 'Porções', 'Unidades', 'Peso (g)'],
          rows.map((x) => [x.name, x.event_type || x.status, x.reason, x.portions, x.units, x.net_weight_g]),
        );
      }
      $('evExport').hidden = false;
    }
    async function load() {
      const [events, products, items] = await Promise.all([
        api('/api/events'),
        api('/api/event-products'),
        productForm ? api('/api/event-products/available') : [],
      ]);
      available = items;
      $('evAdminEvents').replaceChildren();
      events.forEach((x) => {
        line(
          $('evAdminEvents'),
          x.name + ' · ' + x.status,
          () => {
            fill(eventForm, { ...x, service: local(x.service_starts_at) });
            return showSummary(x.id);
          },
          'Abrir',
        );
      });
      $('evAdminProducts').replaceChildren();
      products.forEach((x) =>
        line($('evAdminProducts'), x.name + ' · ' + x.package_type, () => fill(productForm, x), 'Abrir'),
      );
    }
    if (eventForm)
      eventForm.onsubmit = (e) => {
        e.preventDefault();
        busy(eventForm, async () => {
          const f = eventForm.elements,
            id = f.id.value;
          await post(
            '/api/events' + (id ? '/' + id : ''),
            {
              name: f.name.value,
              venue: f.venue.value,
              service_starts_at: date(f.service.value),
              guests: num(f.guests.value),
              notes: f.notes.value,
              status: f.status.value,
              version: Number(f.version.value),
            },
            id ? 'PATCH' : 'POST',
          );
          eventForm.reset();
          feedback('evAdminEvent', 'Evento salvo.');
          await load();
        });
      };
    if (productForm)
      productForm.onsubmit = (e) => {
        e.preventDefault();
        busy(productForm, async () => {
          const f = productForm.elements,
            v = Number(f.version.value),
            id = Number(f.item_id.value);
          if (!id) throw Error('Escolha o produto na lista.');
          await post(
            '/api/event-products' + (v ? '/' + id : ''),
            {
              item_id: id,
              package_type: f.package_type.value,
              units_per_package: f.units_per_package.value.replace(',', '.'),
              standard_net_weight_g: num(f.standard_net_weight_g.value),
              tare_g: Number(f.tare_g.value),
              shelf_life_chilled_days: num(f.shelf_life_chilled_days.value),
              shelf_life_frozen_days: num(f.shelf_life_frozen_days.value),
              shelf_life_thawed_days: num(f.shelf_life_thawed_days.value),
              regeneration: f.regeneration.value,
              allergens: f.allergens.value,
              version: v,
            },
            v ? 'PATCH' : 'POST',
          );
          productForm.reset();
          feedback('evAdminProduct', 'Produto salvo.');
          await load();
        });
      };
    $('evExport').onclick = () => {
      if (!summary) return;
      const cell = (v) => {
        let s = String(v ?? '');
        if (/^[=+@-]/.test(s)) s = "'" + s;
        return '"' + s.replaceAll('"', '""') + '"';
      };
      const rows = [
        ['Produto', 'Operação / situação', 'Motivo', 'Porções', 'Unidades', 'Peso (g)'],
        ...[...summary.operations, ...summary.remaining].map((x) => [
          x.name,
          x.event_type || x.status,
          x.reason,
          x.portions,
          x.units,
          x.net_weight_g,
        ]),
      ];
      const u = URL.createObjectURL(
        new Blob(['\ufeff' + rows.map((r) => r.map(cell).join(';')).join('\r\n')], {
          type: 'text/csv;charset=utf-8',
        }),
      );
      const a = el('a');
      a.href = u;
      a.download = 'fechamento-evento-' + summary.event_id + '.csv';
      a.click();
      URL.revokeObjectURL(u);
    };
    load().catch((e) => status(e.message));
  }
})();

CREATE TABLE events (
 id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT events_pkey PRIMARY KEY,
 name text NOT NULL CONSTRAINT events_name_check CHECK (btrim(name) <> ''),
 venue text NOT NULL CONSTRAINT events_venue_check CHECK (btrim(venue) <> ''),
 service_starts_at timestamptz NOT NULL,
 guests integer CONSTRAINT events_guests_check CHECK (guests > 0),
 brand text NOT NULL DEFAULT 'VR' CONSTRAINT events_brand_check CHECK (brand IN ('VR')),
 status text NOT NULL DEFAULT 'PLANEJADO' CONSTRAINT events_status_check CHECK (status IN ('PLANEJADO','ENCERRADO')),
 notes text,
 version bigint NOT NULL DEFAULT 1 CONSTRAINT events_version_check CHECK (version > 0)
);
CREATE UNIQUE INDEX events_name_ci_key ON events (lower(btrim(name)));

CREATE TABLE event_products (
 item_id bigint CONSTRAINT event_products_pkey PRIMARY KEY CONSTRAINT event_products_item_fkey REFERENCES inventory_items(id),
 package_type text NOT NULL CONSTRAINT event_products_package_check CHECK (package_type IN ('BANDEJA','PACOTE','POTE')),
 units_per_package numeric(14,3) NOT NULL CONSTRAINT event_products_units_check CHECK (units_per_package > 0),
 standard_net_weight_g integer CONSTRAINT event_products_weight_check CHECK (standard_net_weight_g > 0),
 tare_g integer NOT NULL DEFAULT 0 CONSTRAINT event_products_tare_check CHECK (tare_g >= 0),
 shelf_life_chilled_days integer CONSTRAINT event_products_chilled_check CHECK (shelf_life_chilled_days > 0),
 shelf_life_frozen_days integer CONSTRAINT event_products_frozen_check CHECK (shelf_life_frozen_days > 0),
 shelf_life_thawed_days integer CONSTRAINT event_products_thawed_check CHECK (shelf_life_thawed_days > 0),
 regeneration text,
 allergens text,
 version bigint NOT NULL DEFAULT 1 CONSTRAINT event_products_version_check CHECK (version > 0),
 CONSTRAINT event_products_shelf_life_check CHECK (shelf_life_chilled_days IS NOT NULL OR shelf_life_frozen_days IS NOT NULL)
);
CREATE TABLE event_weighing_groups (
 id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT event_weighing_groups_pkey PRIMARY KEY,
 gross_total_g integer NOT NULL CONSTRAINT event_weighing_groups_gross_check CHECK (gross_total_g > 0),
 package_count integer NOT NULL CONSTRAINT event_weighing_groups_count_check CHECK (package_count > 0),
 tare_each_g integer NOT NULL CONSTRAINT event_weighing_groups_tare_check CHECK (tare_each_g >= 0),
 actor_id bigint NOT NULL CONSTRAINT event_weighing_groups_actor_fkey REFERENCES users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT event_weighing_groups_net_check CHECK (gross_total_g::bigint > package_count::bigint * tare_each_g)
);
CREATE TABLE packed_portions (
 id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT packed_portions_pkey PRIMARY KEY,
 event_id bigint NOT NULL CONSTRAINT packed_portions_event_fkey REFERENCES events(id),
 stock_lot_id bigint NOT NULL CONSTRAINT packed_portions_lot_fkey REFERENCES stock_lots(id),
 origin_lot_id bigint NOT NULL CONSTRAINT packed_portions_origin_fkey REFERENCES stock_lots(id),
 entry_movement_id bigint NOT NULL CONSTRAINT packed_portions_entry_fkey REFERENCES movements(id),
 sku_id bigint NOT NULL CONSTRAINT packed_portions_sku_fkey REFERENCES product_skus(id),
 warehouse_id bigint NOT NULL CONSTRAINT packed_portions_warehouse_fkey REFERENCES warehouses(id),
 position integer NOT NULL CONSTRAINT packed_portions_position_check CHECK (position > 0),
 position_total integer NOT NULL CONSTRAINT packed_portions_total_check CHECK (position_total >= position),
 units numeric(14,3) NOT NULL CONSTRAINT packed_portions_units_check CHECK (units > 0),
 net_weight_g integer CONSTRAINT packed_portions_weight_check CHECK (net_weight_g >= 0),
 weight_mode text NOT NULL CONSTRAINT packed_portions_weight_mode_check CHECK (weight_mode IN ('SEM_PESO','PADRAO','GRUPO','INDIVIDUAL')),
 weighing_group_id bigint CONSTRAINT packed_portions_group_fkey REFERENCES event_weighing_groups(id),
 storage text NOT NULL CONSTRAINT packed_portions_storage_check CHECK (storage IN ('REFRIGERADO','CONGELADO')),
 produced_at timestamptz NOT NULL,
 thawed_at timestamptz,
 shelf_life_days_used integer NOT NULL CONSTRAINT packed_portions_shelf_life_check CHECK (shelf_life_days_used > 0),
 expires_on date NOT NULL,
 cook_end_temp_c numeric(4,1),
 chill_end_at timestamptz,
 revision integer NOT NULL DEFAULT 1 CONSTRAINT packed_portions_revision_check CHECK (revision > 0),
 status text NOT NULL DEFAULT 'NA_CAMARA' CONSTRAINT packed_portions_status_check CHECK (status IN ('NA_CAMARA','EM_EVENTO','SERVIDA','DESCARTADA')),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT packed_portions_entry_position_key UNIQUE(entry_movement_id,position),
 CONSTRAINT packed_portions_group_check CHECK ((weight_mode='GRUPO') = (weighing_group_id IS NOT NULL)),
 CONSTRAINT packed_portions_weight_presence_check CHECK ((weight_mode='SEM_PESO') = (net_weight_g IS NULL)),
 CONSTRAINT packed_portions_thaw_check CHECK (thawed_at IS NULL OR (storage='REFRIGERADO' AND thawed_at >= produced_at)),
 CONSTRAINT packed_portions_chill_check CHECK (chill_end_at IS NULL OR chill_end_at >= produced_at)
);
CREATE INDEX idx_packed_portions_lot ON packed_portions(stock_lot_id);
CREATE TABLE packed_portion_events (
 id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT packed_portion_events_pkey PRIMARY KEY,
 packed_portion_id bigint NOT NULL CONSTRAINT packed_portion_events_portion_fkey REFERENCES packed_portions(id),
 operation_id text NOT NULL CONSTRAINT packed_portion_events_operation_key UNIQUE,
 event_type text NOT NULL CONSTRAINT packed_portion_events_type_check CHECK (event_type IN ('PRODUZIDA','LEVADA_AO_EVENTO','RETORNADA','DESCONGELADA','SERVIDA','DESCARTADA','ETIQUETA_REIMPRESSA')),
 movement_id bigint CONSTRAINT packed_portion_events_movement_fkey REFERENCES movements(id),
 previous_warehouse_id bigint CONSTRAINT packed_portion_events_previous_warehouse_fkey REFERENCES warehouses(id),
 next_warehouse_id bigint CONSTRAINT packed_portion_events_next_warehouse_fkey REFERENCES warehouses(id),
 previous_expires_on date,
 next_expires_on date,
 reason text,
 actor_id bigint NOT NULL CONSTRAINT packed_portion_events_actor_fkey REFERENCES users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT packed_portion_events_reason_check CHECK (event_type <> 'DESCARTADA' OR (reason IS NOT NULL AND btrim(reason) <> ''))
);
ALTER TABLE print_jobs ADD COLUMN packed_portion_id bigint CONSTRAINT print_jobs_portion_fkey REFERENCES packed_portions(id);
ALTER TABLE print_jobs ADD CONSTRAINT print_jobs_portion_revision_key UNIQUE(packed_portion_id,revision);
ALTER TABLE print_jobs ADD CONSTRAINT print_jobs_single_target_check CHECK (num_nonnulls(crate_id,packed_portion_id) <= 1);
ALTER TABLE print_jobs DROP CONSTRAINT print_jobs_test_targets_device;
ALTER TABLE print_jobs ADD CONSTRAINT print_jobs_test_targets_device CHECK (crate_id IS NOT NULL OR packed_portion_id IS NOT NULL OR device_id IS NOT NULL OR status IN ('SENT','CANCELLED'));
INSERT INTO permissions(resource,action) VALUES ('events','read'),('events','write') ON CONFLICT DO NOTHING;
INSERT INTO profile_permissions(profile_id,permission_id)
SELECT p.id,perm.id FROM profiles p CROSS JOIN permissions perm
WHERE p.name IN ('Diretor','Gerente') AND perm.resource='events'
ON CONFLICT DO NOTHING;

CREATE TABLE event_operation_replays (
 operation_id text CONSTRAINT event_operation_replays_pkey PRIMARY KEY,
 request_hash text NOT NULL,
 actor_id bigint NOT NULL CONSTRAINT event_operation_replays_actor_fkey REFERENCES users(id),
 result jsonb NOT NULL
);

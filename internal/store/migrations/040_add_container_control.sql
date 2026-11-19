ALTER TABLE hosts ADD COLUMN container_control INTEGER;
ALTER TABLE host_containers ADD COLUMN restart_policy TEXT;
ALTER TABLE host_containers ADD COLUMN restart_count INTEGER NOT NULL DEFAULT 0;

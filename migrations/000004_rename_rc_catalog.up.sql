-- The catalog also holds the success code "00", so its tables are renamed
-- from error_* to rc_* (the convention read by kingler's errcatalog.NewSQL).
ALTER TABLE error_general RENAME TO rc_general;
ALTER TABLE error_feature RENAME TO rc_feature;
ALTER TABLE rc_general RENAME CONSTRAINT error_general_pkey TO rc_general_pkey;
ALTER TABLE rc_feature RENAME CONSTRAINT error_feature_pkey TO rc_feature_pkey;

INSERT INTO rc_general (rc, title, description) VALUES
    ('00', 'Berhasil', 'Permintaan berhasil diproses.');

-- Error message catalog read by kingler's errcatalog.NewSQL. Table names and
-- columns are a convention shared by every service: error_feature is resolved
-- by (rc, type), error_general by rc alone.
CREATE TABLE error_general (
    rc          VARCHAR(64)  PRIMARY KEY,
    title       VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL
);

CREATE TABLE error_feature (
    rc          VARCHAR(64)  NOT NULL,
    type        VARCHAR(255) NOT NULL,
    title       VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL,
    PRIMARY KEY (rc, type)
);

INSERT INTO error_general (rc, title, description) VALUES
    ('ERR-SYSTEM-001',  'Kesalahan sistem',       'Terjadi kesalahan pada sistem. Silakan coba lagi nanti.'),
    ('ERR-REQUEST-001', 'Permintaan tidak valid', 'Periksa kembali data yang Anda kirim.'),
    ('ERR-EXAMPLE-001', 'Data tidak ditemukan',   'Data yang dicari tidak ditemukan.');

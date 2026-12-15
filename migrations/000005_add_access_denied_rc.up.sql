-- ERR-ACCESS-001: a caller not allowed on the REST port (server.rest_callers),
-- rendered with HTTP 403 by kingler's httpapi.CallerAllowlist.
INSERT INTO rc_general (rc, title, description) VALUES
    ('ERR-ACCESS-001', 'Akses ditolak', 'Pemanggil tidak diizinkan mengakses layanan ini.');

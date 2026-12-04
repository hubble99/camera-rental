-- Seed data produk untuk demo / uji coba.
-- Jalankan SETELAH ddl.sql.
--
-- Aman dijalankan berulang kali: produk dengan nama yang sudah ada tidak di-insert lagi
-- (WHERE NOT EXISTS), jadi tidak akan muncul data dobel.
--
-- rate   = harga sewa per hari (Rupiah)
-- status = TRUE available, FALSE unavailable (disewa / rusak / hilang)
-- package / description boleh NULL

INSERT INTO products (name, package, rate, status, description)
SELECT v.name, v.package, v.rate, v.status, v.description
FROM (VALUES
    -- angka pertama = urutan insert, supaya id produk selalu sama dengan urutan di file ini
    -- ===== Mirrorless full frame =====
    (1, 'Sony A7 III',
     'Body + lensa Sony FE 28-70mm f/3.5-5.6 + 2 baterai + charger + SD card 64GB',
     250000, TRUE,
     'Mirrorless full frame 24MP, cocok untuk foto prewedding, event, dan video 4K.'),
    (2, 'Sony A7 IV',
     'Body + lensa Sony FE 24-105mm f/4 G + 2 baterai + charger + SD card 128GB',
     400000, TRUE,
     'Full frame 33MP dengan autofocus real-time tracking, video 4K 60p.'),
    (3, 'Canon EOS R6',
     'Body + lensa Canon RF 24-105mm f/4L + 2 baterai + charger + SD card 64GB',
     350000, TRUE,
     'Full frame 20MP dengan stabilisasi IBIS, unggul di kondisi minim cahaya.'),
    (4, 'Nikon Z6 II',
     'Body + lensa Nikon Z 24-70mm f/4 S + 2 baterai + charger',
     300000, TRUE,
     'Full frame 24.5MP dual card slot, andal untuk wedding dan dokumentasi.'),

    -- ===== Mirrorless APS-C =====
    (5, 'Fujifilm X-T4',
     'Body + lensa Fujifilm XF 18-55mm f/2.8-4 + 3 baterai + charger',
     275000, TRUE,
     'APS-C 26MP dengan film simulation khas Fujifilm dan IBIS.'),
    (6, 'Fujifilm X-S10',
     'Body + lensa Fujifilm XC 15-45mm + baterai + charger',
     175000, TRUE,
     'Ringkas dan ringan, cocok untuk traveling dan konten harian.'),
    (7, 'Canon EOS M50 Mark II',
     'Body + lensa EF-M 15-45mm + baterai + charger + SD card 32GB',
     125000, TRUE,
     'Kamera vlog dengan layar flip, ramah untuk pemula.'),
    (8, 'Sony ZV-E10',
     'Body + lensa Sony 16-50mm + baterai + charger',
     150000, FALSE,
     'Kamera vlog APS-C. Saat ini sedang diservis (unavailable).'),

    -- ===== DSLR =====
    (9, 'Canon EOS 80D',
     'Body + lensa EF-S 18-135mm + baterai + charger + SD card 32GB',
     150000, TRUE,
     'DSLR 24MP serbaguna, cocok untuk belajar fotografi.'),

    -- ===== Action cam, gimbal camera, drone =====
    (10, 'GoPro HERO12 Black',
     'Kamera + 2 baterai + chest mount + head strap + SD card 64GB',
     100000, TRUE,
     'Action camera tahan air hingga 10 meter, video 5.3K.'),
    (11, 'DJI Osmo Pocket 3',
     'Unit + wide angle lens + tas + kabel USB-C',
     125000, TRUE,
     'Kamera gimbal saku sensor 1 inci, praktis untuk vlog.'),
    (12, 'DJI Mini 4 Pro',
     'Drone + remote DJI RC 2 + 3 baterai + charging hub + tas',
     450000, FALSE,
     'Drone di bawah 249 gram, video 4K. Saat ini sedang disewa (unavailable).'),

    -- ===== Lensa (tanpa paket) =====
    (13, 'Lensa Sony FE 85mm f/1.8',
     NULL,
     100000, TRUE,
     NULL)
) AS v(ord, name, package, rate, status, description)
WHERE NOT EXISTS (
    SELECT 1 FROM products p WHERE p.name = v.name
)
ORDER BY v.ord;

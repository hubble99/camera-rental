-- Seed data untuk demo / uji coba: produk, user, booking, dan payment.
-- Jalankan SETELAH ddl.sql (booking butuh produk & user yang sudah ada).
--
-- Aman dijalankan berulang kali: data yang sudah ada tidak di-insert lagi
-- (WHERE NOT EXISTS / ON CONFLICT DO NOTHING), jadi tidak akan muncul data dobel.

-- =====================================================================
-- 1. PRODUK
-- rate   = harga sewa per hari (Rupiah)
-- status = TRUE available, FALSE unavailable (disewa / rusak / hilang)
-- package / description boleh NULL
-- =====================================================================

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

-- =====================================================================
-- 2. USER
-- Semua password: password123 (hash bcrypt yang sama dengan akun admin di ddl.sql).
-- Wallet sengaja bervariasi untuk demo:
--   budi  750.000   → cukup untuk membayar booking pending miliknya (BKSEED-0011)
--   andi  0         → demo "saldo wallet tidak cukup"
--   maya  0, tanpa booking → demo hapus akun berhasil
--   user lain punya histori booking → demo hapus akun ditolak (409)
-- =====================================================================

INSERT INTO users (email, password, full_name, role, wallet)
SELECT v.email, '$2a$10$q//o/cA2anjBk7wfMcVdCu7nNbC.jcIoLp44fcim9W9hxfh9IZPve', v.full_name, 'user', v.wallet
FROM (VALUES
    (1, 'budi.santoso@example.com',   'Budi Santoso',   750000),
    (2, 'siti.rahma@example.com',     'Siti Rahmawati', 1200000),
    (3, 'andi.pratama@example.com',   'Andi Pratama',   0),
    (4, 'dewi.lestari@example.com',   'Dewi Lestari',   300000),
    (5, 'rizky.ramadhan@example.com', 'Rizky Ramadhan', 2000000),
    (6, 'maya.putri@example.com',     'Maya Putri',     0)
) AS v(ord, email, full_name, wallet)
ORDER BY v.ord
ON CONFLICT (email) DO NOTHING;

-- =====================================================================
-- 3. BOOKING
-- Tanggal relatif terhadap hari ini supaya seed tetap masuk akal kapan pun dijalankan.
-- total_price = rate produk x jumlah hari (inklusif), dihitung di SQL agar konsisten.
-- expires_at  = created_at + 30 menit (sama seperti aturan aplikasi), KECUALI:
--   BKSEED-0011 sengaja 1 hari supaya bisa didemokan pembayaran sukses kapan saja hari itu.
--
--   0001-0007  paid, rental sudah selesai (produk sudah dikembalikan → available)
--   0008       paid, sedang disewa → cocok dengan status DJI Mini 4 Pro = FALSE
--   0009       expired (tidak dibayar)
--   0010       pending tapi sudah lewat expires_at → dibayar = 400, status jadi expired
--   0011       pending aktif → bisa dibayar
-- =====================================================================

INSERT INTO bookings (user_id, product_id, booking_code, start_date, end_date, total_price,
                      booking_status, expires_at, created_at)
SELECT u.id,
       p.id,
       v.code,
       v.start_date,
       v.end_date,
       p.rate * ((v.end_date - v.start_date) + 1),
       v.status,
       COALESCE(v.expires_at, v.created_at + INTERVAL '30 minutes'),
       v.created_at
FROM (VALUES
    ('BKSEED-0001', 'budi.santoso@example.com',   'Sony A7 III',           CURRENT_DATE - 30, CURRENT_DATE - 28, 'paid',    NOW() - INTERVAL '32 days', NULL::timestamptz),
    ('BKSEED-0002', 'siti.rahma@example.com',     'Canon EOS R6',          CURRENT_DATE - 25, CURRENT_DATE - 24, 'paid',    NOW() - INTERVAL '27 days', NULL),
    ('BKSEED-0003', 'andi.pratama@example.com',   'GoPro HERO12 Black',    CURRENT_DATE - 21, CURRENT_DATE - 17, 'paid',    NOW() - INTERVAL '22 days', NULL),
    ('BKSEED-0004', 'dewi.lestari@example.com',   'Fujifilm X-T4',         CURRENT_DATE - 15, CURRENT_DATE - 14, 'paid',    NOW() - INTERVAL '16 days', NULL),
    ('BKSEED-0005', 'rizky.ramadhan@example.com', 'Sony A7 IV',            CURRENT_DATE - 10, CURRENT_DATE - 8,  'paid',    NOW() - INTERVAL '12 days', NULL),
    ('BKSEED-0006', 'budi.santoso@example.com',   'DJI Osmo Pocket 3',     CURRENT_DATE - 7,  CURRENT_DATE - 7,  'paid',    NOW() - INTERVAL '8 days',  NULL),
    ('BKSEED-0007', 'siti.rahma@example.com',     'Nikon Z6 II',           CURRENT_DATE - 5,  CURRENT_DATE - 3,  'paid',    NOW() - INTERVAL '6 days',  NULL),
    ('BKSEED-0008', 'rizky.ramadhan@example.com', 'DJI Mini 4 Pro',        CURRENT_DATE - 1,  CURRENT_DATE + 2,  'paid',    NOW() - INTERVAL '2 days',  NULL),
    ('BKSEED-0009', 'andi.pratama@example.com',   'Canon EOS 80D',         CURRENT_DATE - 3,  CURRENT_DATE - 2,  'expired', NOW() - INTERVAL '4 days',  NULL),
    ('BKSEED-0010', 'dewi.lestari@example.com',   'Fujifilm X-S10',        CURRENT_DATE + 2,  CURRENT_DATE + 3,  'pending', NOW() - INTERVAL '2 hours', NULL),
    ('BKSEED-0011', 'budi.santoso@example.com',   'Canon EOS M50 Mark II', CURRENT_DATE + 3,  CURRENT_DATE + 4,  'pending', NOW() - INTERVAL '5 minutes', NOW() + INTERVAL '1 day')
) AS v(code, email, product, start_date, end_date, status, created_at, expires_at)
JOIN users u ON u.email = v.email
JOIN products p ON p.name = v.product
ORDER BY v.code
ON CONFLICT (booking_code) DO NOTHING;

-- =====================================================================
-- 4. PAYMENT (hanya untuk booking yang paid)
-- amount = total_price booking, paid_at = 10 menit setelah booking dibuat.
-- =====================================================================

INSERT INTO payments (booking_id, amount, payment_method, payment_status, paid_at)
SELECT b.id, b.total_price, v.method, 'paid', b.created_at + INTERVAL '10 minutes'
FROM (VALUES
    ('BKSEED-0001', 'wallet'),
    ('BKSEED-0002', 'transfer'),
    ('BKSEED-0003', 'transfer'),
    ('BKSEED-0004', 'wallet'),
    ('BKSEED-0005', 'wallet'),
    ('BKSEED-0006', 'transfer'),
    ('BKSEED-0007', 'wallet'),
    ('BKSEED-0008', 'transfer')
) AS v(code, method)
JOIN bookings b ON b.booking_code = v.code AND b.booking_status = 'paid'
ORDER BY v.code
ON CONFLICT (booking_id) DO NOTHING;

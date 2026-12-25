# Entity Relationship Diagram (ERD)

# Arsip Silsilah Keluarga Kasdho

**Versi:** 1.1  
**Database:** PostgreSQL 15+ (Supabase)  
**Status:** Draft — Technical Design

---

## 1. Overview

| No. | Table              | Description                                           |
| --- | ------------------ | ----------------------------------------------------- |
| 1   | `persons`          | Identitas anggota keluarga                            |
| 2   | `parentage_groups` | Orang tua biologis (satu atau dua) dan lineage parent |
| 3   | `group_children`   | Anak biologis dalam satu kelompok orang tua           |
| 4   | `adoptions`        | Hubungan orang tua angkat dan anak                    |
| 5   | `marriages`        | Hubungan pernikahan                                   |
| 6   | `code_history`     | Riwayat perubahan Family Code                         |
| 7   | `family_settings`  | Konfigurasi utama keluarga                            |

`persons.id` adalah identitas permanen. Family Code bukan primary key karena dapat berubah. Setiap fakta hubungan hanya disimpan di satu tempat.

---

## 2. Entity Relationship Diagram

```mermaid
erDiagram
    PERSONS {
        bigint id PK
        uuid public_id UK
        varchar full_name
        varchar city
        varchar family_role "A, M, atau NULL"
        boolean is_deceased
        varchar family_code UK
        varchar code_mode
        integer generation
        timestamptz created_at
        timestamptz updated_at
    }
    PARENTAGE_GROUPS {
        bigint id PK
        bigint parent_1_id FK
        bigint parent_2_id FK
        bigint lineage_parent_id FK
        timestamptz created_at
        timestamptz updated_at
    }
    GROUP_CHILDREN {
        bigint child_id PK, FK
        bigint parentage_group_id FK
        bigint lineage_parent_id FK
        smallint child_order
        varchar verification_status
        timestamptz created_at
    }
    ADOPTIONS {
        bigint id PK
        bigint parent_id FK
        bigint child_id FK
        varchar status
        boolean is_display_parent
        smallint display_order
        varchar verification_status
        timestamptz created_at
    }
    MARRIAGES {
        bigint id PK
        bigint person_1_id FK
        bigint person_2_id FK
        smallint person_1_order
        smallint person_2_order
        date marriage_date
        date divorce_date
        varchar status
        bigint code_anchor_person_id FK
        timestamptz created_at
        timestamptz updated_at
    }
    CODE_HISTORY {
        bigint id PK
        bigint person_id FK
        varchar old_code
        varchar new_code
        timestamptz changed_at
    }
    FAMILY_SETTINGS {
        smallint id PK
        bigint root_person_id FK
        timestamptz updated_at
    }

    PERSONS ||--o{ PARENTAGE_GROUPS : "parent / lineage"
    PARENTAGE_GROUPS ||--o{ GROUP_CHILDREN : "contains"
    PERSONS ||--o| GROUP_CHILDREN : "biological child"
    PERSONS ||--o{ ADOPTIONS : "adoptive parent"
    PERSONS ||--o{ ADOPTIONS : "adopted child"
    PERSONS ||--o{ MARRIAGES : "spouse / anchor"
    PERSONS ||--o{ CODE_HISTORY : "has history"
    PERSONS ||--o| FAMILY_SETTINGS : "root person"
```

---

## 3. Table Definitions

### 3.1 persons

| Column        | Data Type    | Constraint                                    | Description           |
| ------------- | ------------ | --------------------------------------------- | --------------------- |
| `id`          | BIGINT       | PK                                            | ID permanen           |
| `public_id`   | UUID         | NOT NULL, UNIQUE, DEFAULT `gen_random_uuid()` | ID untuk akses publik |
| `full_name`   | VARCHAR(150) | NOT NULL                                      | Nama lengkap          |
| `city`        | VARCHAR(150) | NULL                                          | Kota, opsional        |
| `family_role` | VARCHAR(1)   | NULL                                          | `A`, `M`, atau NULL   |
| `is_deceased` | BOOLEAN      | NOT NULL, DEFAULT false                       | Status meninggal      |
| `family_code` | VARCHAR(100) | NULL, UNIQUE (deferrable)                     | Family Code           |
| `code_mode`   | VARCHAR(10)  | NOT NULL, DEFAULT `auto`                      | `auto` atau `manual`  |
| `generation`  | INTEGER      | NULL                                          | Tingkat generasi      |
| `created_at`  | TIMESTAMPTZ  | NOT NULL                                      | Waktu pencatatan      |
| `updated_at`  | TIMESTAMPTZ  | NOT NULL                                      | Waktu pembaruan       |

`family_role` dihitung sistem, tidak diisi bebas. Aturannya berurutan:

1. `A`: root, atau keturunan biologis root melalui salah satu orang tua.
2. `M`: bukan `A`, dan pernah menikah dengan anggota `A`.
3. NULL: selain itu, misalnya anak angkat yang belum menikah dengan anggota `A`, anak bawaan menantu, atau keturunan anak angkat dengan pasangan bukan `A`.

Root disimpan sebagai `A`, tetapi ditampilkan tanpa penanda dan tanpa Family Code.

### 3.2 parentage_groups

| Column              | Data Type   | Constraint   | Description                                |
| ------------------- | ----------- | ------------ | ------------------------------------------ |
| `id`                | BIGINT      | PK           | ID kelompok                                |
| `parent_1_id`       | BIGINT      | FK, NOT NULL | Orang tua pertama                          |
| `parent_2_id`       | BIGINT      | FK, NULL     | Orang tua kedua, NULL jika tidak diketahui |
| `lineage_parent_id` | BIGINT      | FK, NULL     | Orang tua acuan Family Code                |
| `created_at`        | TIMESTAMPTZ | NOT NULL     | Waktu pencatatan                           |
| `updated_at`        | TIMESTAMPTZ | NOT NULL     | Waktu pembaruan                            |

- `lineage_parent_id` wajib diisi jika salah satu orang tua ber-role `A`. Nilainya harus orang tua tersebut yang ber-role `A`.
- Jika kedua orang tua `A`, admin memilih salah satu.
- Jika tidak ada orang tua `A`, nilainya NULL.
- Jika dua orang tua diisi, ID yang lebih kecil disimpan di `parent_1_id`.
- Saat orang tua kedua baru diketahui, admin memperbarui kelompok atau memindahkan anak yang sesuai ke kelompok yang benar.

### 3.3 group_children

| Column                | Data Type   | Constraint   | Description                              |
| --------------------- | ----------- | ------------ | ---------------------------------------- |
| `child_id`            | BIGINT      | PK, FK       | Anak; hanya boleh ada di satu kelompok   |
| `parentage_group_id`  | BIGINT      | FK, NOT NULL | Kelompok orang tua biologis              |
| `lineage_parent_id`   | BIGINT      | FK, NULL     | Salinan dari kelompok, diisi trigger     |
| `child_order`         | SMALLINT    | NULL         | Urutan anak di bawah lineage parent      |
| `verification_status` | VARCHAR(20) | NOT NULL     | `verified`, `unverified`, `needs_review` |
| `created_at`          | TIMESTAMPTZ | NOT NULL     | Waktu pencatatan                         |

- `child_order` unik per lineage parent, lintas pernikahan.
- Jika `child_order` NULL, anak dan keturunannya yang `auto` belum mendapat Family Code.
- `lineage_parent_id` disalin agar keunikan urutan bisa dijaga oleh constraint. Trigger mengisinya saat baris disimpan dan saat lineage parent kelompok berubah.

### 3.4 adoptions

| Column                | Data Type   | Constraint              | Description                           |
| --------------------- | ----------- | ----------------------- | ------------------------------------- |
| `id`                  | BIGINT      | PK                      | ID relasi                             |
| `parent_id`           | BIGINT      | FK, NOT NULL            | Orang tua angkat                      |
| `child_id`            | BIGINT      | FK, NOT NULL            | Anak angkat                           |
| `status`              | VARCHAR(10) | NOT NULL                | `active` atau `ended`                 |
| `is_display_parent`   | BOOLEAN     | NOT NULL, DEFAULT false | Penentu posisi di Family Tree         |
| `display_order`       | SMALLINT    | NULL                    | Urutan tampil, tidak memengaruhi kode |
| `verification_status` | VARCHAR(20) | NOT NULL                | Sama seperti `group_children`         |
| `created_at`          | TIMESTAMPTZ | NOT NULL                | Waktu pencatatan                      |

- Adopsi tidak pernah mengubah `family_role`, Family Code, atau generation.
- Pasangan orang tua angkat dicatat sebagai dua baris.
- Adopsi yang dibatalkan diberi status `ended`, tidak dihapus.
- Orang tua biologis yang tidak diketahui tidak dibuat.
- Anak angkat yang juga keturunan biologis Kasdho (misalnya keponakan yang diangkat) tetap `A`. Kode dan posisinya mengikuti garis biologis. Adopsinya tampil sebagai informasi relasi.

### 3.5 marriages

| Column                  | Data Type   | Constraint   | Description                                      |
| ----------------------- | ----------- | ------------ | ------------------------------------------------ |
| `id`                    | BIGINT      | PK           | ID pernikahan                                    |
| `person_1_id`           | BIGINT      | FK, NOT NULL | Pasangan pertama                                 |
| `person_2_id`           | BIGINT      | FK, NOT NULL | Pasangan kedua                                   |
| `person_1_order`        | SMALLINT    | NOT NULL     | Pernikahan ke berapa bagi pasangan pertama       |
| `person_2_order`        | SMALLINT    | NOT NULL     | Pernikahan ke berapa bagi pasangan kedua         |
| `marriage_date`         | DATE        | NULL         | Tanggal pernikahan                               |
| `divorce_date`          | DATE        | NULL         | Tanggal perceraian                               |
| `status`                | VARCHAR(20) | NOT NULL     | `married`, `divorced`, `widowed`                 |
| `code_anchor_person_id` | BIGINT      | FK, NULL     | Anggota `A` yang menjadi acuan kode pasangan `M` |
| `created_at`            | TIMESTAMPTZ | NOT NULL     | Waktu pencatatan                                 |
| `updated_at`            | TIMESTAMPTZ | NOT NULL     | Waktu pembaruan                                  |

- Anchor harus salah satu pasangan, ber-role `A`, dan pasangannya ber-role `M`.
- Pernikahan antara dua anggota `A` tidak memiliki anchor.
- Menantu yang menikah dengan lebih dari satu anggota `A` (misalnya turun ranjang) hanya memiliki satu kode. Default anchor adalah pernikahan paling awal; admin dapat memindahkannya. Pernikahan lain memiliki anchor NULL.
- Pasangan yang sama boleh menikah lagi setelah bercerai; urutannya berbeda.

### 3.6 code_history

| Column       | Data Type    | Constraint   | Description     |
| ------------ | ------------ | ------------ | --------------- |
| `id`         | BIGINT       | PK           | ID riwayat      |
| `person_id`  | BIGINT       | FK, NOT NULL | ID anggota      |
| `old_code`   | VARCHAR(100) | NULL         | Kode sebelumnya |
| `new_code`   | VARCHAR(100) | NULL         | Kode baru       |
| `changed_at` | TIMESTAMPTZ  | NOT NULL     | Waktu perubahan |

### 3.7 family_settings

| Column           | Data Type   | Constraint         | Description     |
| ---------------- | ----------- | ------------------ | --------------- |
| `id`             | SMALLINT    | PK, CHECK `id = 1` | Singleton       |
| `root_person_id` | BIGINT      | FK, NOT NULL       | Kasdho          |
| `updated_at`     | TIMESTAMPTZ | NOT NULL           | Waktu pembaruan |

---

## 4. Family Code Rules

### 4.1 Format

| Pemilik         | Format                        | Contoh        |
| --------------- | ----------------------------- | ------------- |
| Root            | Tanpa kode                    | Kasdho        |
| Keturunan darah | `XX`, `XX-XX`, dan seterusnya | `01`, `01-02` |
| Pasangan root   | `M[N]`                        | `M1`, `M2`    |
| Menantu         | `[Kode anchor]-M[N]`          | `01-M1`       |
| Role NULL       | Tanpa kode                    | Anak angkat   |

`N` adalah urutan pernikahan milik anchor. Nomor dapat melompat jika pernikahan lain anchor tersebut adalah dengan anggota `A`, atau dengan menantu yang kodenya mengacu ke anchor lain. Kode pasangan tidak pernah menjadi prefix kode anak.

Pola kode (berlaku juga untuk kode manual):

```text
^([0-9]{2,}(-[0-9]{2,})*(-M[0-9]+)?|M[0-9]+)$
```

### 4.2 Algoritma Regenerasi

Dijalankan setiap kali orang tua, lineage parent, urutan anak, pernikahan, atau kode berubah.

1. Hitung ulang `family_role` seluruh anggota (bagian 3.1).
2. Telusuri keturunan dari root melalui `lineage_parent_id`.
3. `generation` = generation lineage parent + 1, termasuk untuk mode manual.
4. Untuk mode auto: root sebagai lineage parent menghasilkan `pad2(child_order)`; selain itu `kode_parent + "-" + pad2(child_order)`. Jika kode parent (bukan root) atau `child_order` kosong, kode menjadi NULL.
5. Mode manual dipertahankan dan menjadi anchor bagi keturunannya.
6. Hitung ulang kode dan generation pasangan `M` dari anchor. Root sebagai anchor menghasilkan `M[N]`. Kode manual pasangan dipertahankan.
7. Anggota ber-role NULL: kode dan generation NULL, mode `auto`. Anggota yang kehilangan role karena koreksi data ditampilkan di preview.
8. Periksa konflik, lalu tampilkan preview.
9. Setelah admin konfirmasi, simpan semuanya dan `code_history` dalam satu transaksi.

Cek konflik dan penyimpanan harus melihat data yang sama. Gunakan transaksi `SERIALIZABLE` atau advisory lock.

---

## 5. Kasus Khusus

| Kasus                                                       | Hasil                                                                                   |
| ----------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| `A` menikah dengan `A`                                      | Keduanya tetap `A`, kode tetap, tanpa suffix M, tanpa anchor                            |
| Anak dari dua anggota `A`                                   | Satu kelompok, satu lineage parent, tampil sekali; orang tua lain hanya mendapat tautan |
| Orang tua `A` beda generasi                                 | Generation anak mengikuti lineage parent                                                |
| Anak angkat                                                 | Role NULL, tanpa kode, tampil di bawah display parent dengan penanda adopsi             |
| Anak angkat menikah dengan `A` (termasuk saudara angkatnya) | Menjadi `M`; anaknya `A` mengikuti orang tua yang `A`                                   |
| Anak angkat menikah dengan bukan `A`                        | Anaknya role NULL, tanpa kode, tampil di bawahnya                                       |
| Anak bawaan menantu                                         | Role NULL, tampil di bawah orang tua biologisnya                                        |
| Anak biologis Kasdho yang diangkat keluarga lain            | Tetap `A`, posisi mengikuti garis biologis                                              |

Posisi utama di Family Tree, berurutan:

1. Lineage parent biologis.
2. Untuk pasangan `M`: di sebelah anchor.
3. Display parent adopsi yang `active`.
4. Orang tua biologis (`parent_1_id`) untuk kelompok tanpa lineage parent.

Orang yang sudah tampil lewat aturan yang lebih tinggi tidak digambar ulang. Hubungan lainnya tampil sebagai tautan.

---

## 6. Database Constraints

Potongan SQL berikut adalah spesifikasi dan belum diuji; DDL lengkap ada di `DATABASE_SCHEMA.md`.

```sql
-- persons
ALTER TABLE persons
  ADD CONSTRAINT uq_family_code UNIQUE (family_code)
      DEFERRABLE INITIALLY DEFERRED,
  ADD CONSTRAINT ck_role CHECK (family_role IN ('A','M')),
  ADD CONSTRAINT ck_mode CHECK (code_mode IN ('auto','manual')),
  ADD CONSTRAINT ck_gen CHECK (generation >= 0),
  ADD CONSTRAINT ck_name CHECK (btrim(full_name) <> ''),
  ADD CONSTRAINT ck_code CHECK (family_code ~
      '^([0-9]{2,}(-[0-9]{2,})*(-M[0-9]+)?|M[0-9]+)$');

-- parentage_groups
ALTER TABLE parentage_groups
  ADD CONSTRAINT uq_parents UNIQUE NULLS NOT DISTINCT (parent_1_id, parent_2_id),
  ADD CONSTRAINT ck_parent_order CHECK (parent_1_id < parent_2_id),
  ADD CONSTRAINT ck_lineage CHECK (
      lineage_parent_id IS NULL
      OR lineage_parent_id = parent_1_id
      OR lineage_parent_id IS NOT DISTINCT FROM parent_2_id);

-- group_children
ALTER TABLE group_children
  ADD CONSTRAINT uq_child_order UNIQUE (lineage_parent_id, child_order)
      DEFERRABLE INITIALLY DEFERRED,
  ADD CONSTRAINT ck_child_order CHECK (child_order > 0);

-- adoptions
CREATE UNIQUE INDEX uq_adoption_active ON adoptions (parent_id, child_id)
  WHERE status = 'active';
CREATE UNIQUE INDEX uq_display_parent ON adoptions (child_id)
  WHERE is_display_parent AND status = 'active';
ALTER TABLE adoptions
  ADD CONSTRAINT ck_not_self CHECK (parent_id <> child_id),
  ADD CONSTRAINT ck_status CHECK (status IN ('active','ended'));

-- marriages
ALTER TABLE marriages
  ADD CONSTRAINT ck_couple CHECK (person_1_id <> person_2_id),
  ADD CONSTRAINT ck_order CHECK (person_1_order > 0 AND person_2_order > 0),
  ADD CONSTRAINT ck_marriage_status
      CHECK (status IN ('married','divorced','widowed')),
  ADD CONSTRAINT ck_anchor CHECK (
      code_anchor_person_id IN (person_1_id, person_2_id));
-- satu menantu hanya punya satu anchor
CREATE UNIQUE INDEX uq_inlaw_anchor ON marriages (
  (CASE WHEN code_anchor_person_id = person_1_id
        THEN person_2_id ELSE person_1_id END))
  WHERE code_anchor_person_id IS NOT NULL;
```

Validasi lintas baris (trigger atau service layer, dalam transaksi):

- Tidak ada siklus pada gabungan hubungan biologis dan adopsi.
- Orang tua biologis seorang anak tidak boleh sekaligus tercatat sebagai orang tua angkatnya.
- Nomor urutan pernikahan unik per orang, baik ia tercatat sebagai `person_1` maupun `person_2`.
- Lineage parent dan anchor memenuhi syarat role.
- Root tidak memiliki orang tua.

Index tambahan: semua kolom foreign key, serta `code_history (person_id, changed_at)`.

### ON DELETE

- Semua foreign key hubungan dan `family_settings`: `RESTRICT`.
- `code_history.person_id`: `CASCADE`.
- Kelompok orang tua tanpa anak boleh dihapus.

---

## 7. Keamanan Akses Publik

- Aktifkan RLS pada ketujuh tabel tanpa policy untuk `anon` dan `authenticated`.
- Buat view `public_persons`, `public_parentage`, `public_adoptions`, dan `public_marriages` dengan daftar kolom eksplisit.
- Semua referensi orang pada view memakai `public_id`, bukan `id`.
- `REVOKE ALL` dari `anon` dan `authenticated` pada setiap view, lalu `GRANT SELECT` saja.
- View berjalan dengan hak pemiliknya (tanpa `security_invoker`), sehingga kolom yang dipilih di view menjadi batas akses. Peringatan linter Supabase untuk hal ini sudah diperhitungkan.
- Jangan sertakan tanggal nikah, tanggal cerai, riwayat kode, status verifikasi, atau timestamp.

---

## 8. Related Documentation

`PRD.md`, `ERD.md`, `DATABASE_SCHEMA.md`, `FAMILY_CODE_SPEC.md`, `API_SPEC.md`, `UI_UX_SPEC.md`, `IMPLEMENTATION_PLAN.md`.

---

**Document Status:** Draft v1.1  
**Project:** Arsip Silsilah Keluarga Kasdho  
**Database:** Supabase PostgreSQL

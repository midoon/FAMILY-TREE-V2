# PRODUCT REQUIREMENTS DOCUMENT (PRD)

# Arsip Silsilah Keluarga Kasdho

**Versi:** 1.1  
**Status:** Draft  
**Bahasa:** Indonesia  
**Jenis Produk:** Aplikasi arsip dan visualisasi silsilah keluarga

---

## 1. PROJECT OVERVIEW

### 1.1 Latar Belakang

Keluarga Kasdho memiliki dokumentasi silsilah keluarga yang sebelumnya telah diterbitkan dalam bentuk buku pada tahun 2014.

Dokumentasi tersebut perlu dikembangkan menjadi arsip digital agar informasi hubungan keluarga dapat disimpan, dikelola, ditelusuri, dan diakses dengan lebih mudah.

Aplikasi ini akan menjadi media digital untuk menampilkan silsilah keluarga Kasdho dalam bentuk pohon keluarga interaktif (_interactive family tree_).

Selain menyediakan akses publik untuk melihat silsilah, aplikasi juga menyediakan aplikasi administrasi lokal untuk mengelola data anggota dan hubungan keluarga.

### 1.2 Tujuan Produk

1. Mendigitalisasi dokumentasi silsilah keluarga Kasdho.
2. Menyediakan visualisasi pohon keluarga yang interaktif.
3. Memudahkan pencarian anggota keluarga berdasarkan nama dan Family Code.
4. Menyimpan hubungan keturunan biologis, adopsi, dan pernikahan secara terstruktur.
5. Memudahkan administrator memperbarui informasi silsilah.
6. Menyediakan mekanisme impor dan ekspor data untuk kebutuhan backup dan pertukaran data.
7. Menjaga agar informasi pribadi anggota keluarga tidak terekspos secara berlebihan.

### 1.3 Prinsip Produk

- Database menjadi sumber data utama (_single source of truth_).
- Setiap orang hanya memiliki satu identitas permanen.
- Family Code merupakan identitas silsilah yang dapat berubah.
- Hubungan biologis, adopsi, dan pernikahan harus dibedakan.
- Satu orang tidak boleh muncul sebagai beberapa identitas di pohon keluarga.
- Perubahan struktur silsilah harus menjaga integritas data.
- Website publik hanya menyediakan informasi yang memang diperuntukkan bagi publik.
- Pengelolaan data dilakukan melalui aplikasi admin lokal.

---

## 2. PRODUCT SCOPE

### 2.1 MVP Scope

**A. Public Website** — dapat diakses tanpa login dan hanya memiliki hak akses baca.

- Interactive Family Tree.
- Expand dan collapse cabang keluarga.
- Pencarian berdasarkan nama dan Family Code.
- Informasi anggota keluarga.
- Penanda anggota meninggal.
- Filter atau halaman arsip anggota meninggal.
- Informasi hubungan keluarga.
- Download/export CSV publik.

**B. Local Admin Application** — berjalan di komputer administrator.

- Tambah, edit, dan hapus anggota dengan validasi relasi.
- Mengelola hubungan orang tua dan anak, adopsi, dan pernikahan.
- Mengatur Family Code otomatis atau manual.
- Mengatur lineage parent dan urutan anak.
- Mengelola status meninggal.
- Import dan export CSV.
- Preview perubahan Family Code.
- Validasi integritas hubungan keluarga.

### 2.2 Out of Scope MVP

- Upload foto, dokumen, dan lampiran.
- Galeri foto keluarga.
- Timeline sejarah keluarga.
- Komunikasi antaranggota.
- Registrasi dan login pengunjung publik.
- Multi-admin dan manajemen hak akses kompleks.
- Aplikasi mobile native.
- Notifikasi.
- Pengelolaan informasi pribadi yang sensitif.
- Integrasi dengan media sosial.

---

## 3. SYSTEM ARCHITECTURE

### 3.1 Gambaran Arsitektur

Public website dan local admin application dibuat terpisah, dengan Supabase PostgreSQL sebagai database pusat.

### 3.2 Public Website

Teknologi: Next.js, TypeScript, Supabase, Vercel.

Tanggung jawab: menampilkan pohon keluarga, pencarian, detail anggota, arsip meninggal, CSV export, dan mengambil data publik dari Supabase. Website bersifat read-only dan hanya mengakses view publik.

### 3.3 Local Admin Application

- Frontend: Vue 3, TypeScript, Vite (`http://localhost:5173`).
- Backend: Go dengan Gorilla Mux (`http://localhost:8080`).
- Database: Supabase PostgreSQL.

Backend Go menyediakan REST API admin, mengelola CRUD dan Family Code, memproses CSV, memvalidasi relasi, dan mengelola transaksi database.

Aplikasi admin tidak di-host di Vercel.

### 3.4 Database Connection

- Go backend terhubung langsung ke Supabase PostgreSQL dengan credential di file `.env`.
- Credential database tidak boleh dikirim ke frontend Vue.
- File `.env` tidak boleh masuk repository Git.
- Koneksi PostgreSQL harus menggunakan SSL.
- Go backend secara default hanya bind ke `127.0.0.1`.
- CORS hanya mengizinkan origin frontend lokal.
- API admin tidak boleh terbuka ke internet atau jaringan lokal secara default.
- Privileged database credentials tidak boleh diekspos ke browser.

### 3.5 Repository Structure

```text
kasdho-family/
├── apps/
│   ├── public/          Next.js application
│   └── admin/
│       ├── frontend/    Vue 3 application
│       └── backend/     Go application
├── database/
│   ├── migrations/
│   └── seeds/
├── docs/
│   ├── PRD.md
│   └── ERD.md
└── README.md
```

`apps/public` di-deploy ke Vercel. Admin berjalan lokal. Database dikelola melalui Supabase.

---

## 4. USER ROLES AND ACCESS

### 4.1 Public Visitor

Tanpa login. Dapat melihat Family Tree, mencari anggota, melihat detail publik, melihat penanda meninggal, dan mengunduh CSV publik. Tidak dapat menambah, mengubah, menghapus, atau mengunggah data.

### 4.2 Administrator

MVP menggunakan satu administrator yang dapat membaca dan mengelola seluruh data. Aplikasi admin tidak menyediakan registrasi publik.

---

## 5. DATA MODEL REQUIREMENTS

Definisi kolom dan constraint ada di `ERD.md`. Bagian ini menetapkan aturan bisnisnya.

### 5.1 Persons

- `id` tidak boleh berubah selama identitas orang tersebut sama.
- `family_code` dapat berubah sesuai aturan silsilah.
- Root Kasdho tidak memiliki Family Code.
- `city` bersifat opsional.
- Tanggal lahir, tempat lahir, tanggal meninggal, alamat lengkap, dan catatan pribadi tidak menjadi bagian MVP.

### 5.2 Family Role

| Nilai | Arti                                               | Penanda       |
| ----- | -------------------------------------------------- | ------------- |
| `A`   | Keturunan biologis Kasdho                          | (A)           |
| `M`   | Bukan keturunan biologis, menikah dengan anggota A | (M)           |
| NULL  | Bukan keduanya                                     | Tanpa (A)/(M) |

- Sistem menghitung role dari hubungan yang tercatat. Admin tidak mengisinya bebas.
- Orang berstatus A tetap A setelah menikah, termasuk dengan sesama keturunan Kasdho.
- Perceraian dan status janda/duda tidak mengubah role.
- Adopsi tidak mengubah role.
- Role hanya berubah jika data hubungan dikoreksi atau dilengkapi, dan perubahan itu muncul di preview.

### 5.3 Display Name

Dibuat dinamis, tidak disimpan di `full_name`.

```text
Karni (A)
Iman (M)
Karni (A) (Alm)
Sari
Sari (Alm)
```

Kasdho ditampilkan tanpa penanda A. Aturan ini konsisten di tree, search, daftar, detail, arsip, dan CSV export. Hubungan adopsi ditandai pada relasinya, bukan pada nama.

### 5.4 Parent-Child Relationship (Biologis)

- Orang tua biologis disimpan sebagai satu kelompok (`parentage_groups`) berisi satu atau dua orang tua.
- Anak biologis dicatat di `group_children` dan hanya boleh berada di satu kelompok.
- Lineage parent ditentukan per kelompok.
- Urutan anak disimpan sekali per anak.
- Status verifikasi disimpan per anak.

### 5.5 Adoption

- Disimpan di tabel `adoptions`, terpisah dari hubungan biologis.
- Status `active` atau `ended`.
- Satu anak dapat memiliki beberapa orang tua angkat; satu dipilih sebagai penentu posisi tampilan.

### 5.6 Marriage Relationship

- Hubungan pernikahan berbeda dari hubungan orang tua dan anak.
- Satu orang dapat memiliki beberapa catatan pernikahan.
- Pasangan yang sudah bercerai atau meninggal tetap dicatat.
- Urutan pernikahan dicatat untuk masing-masing pasangan.
- Menantu memiliki satu anchor untuk kodenya.
- Pernikahan antara dua anggota A tidak memberikan suffix M.

### 5.7 Code History

Menyimpan kode lama, kode baru, dan waktu perubahan untuk audit dan pemeriksaan kesalahan.

### 5.8 Family Settings

Satu root: Kasdho, tanpa Family Code, generation 0.

---

## 6. FAMILY TREE BUSINESS RULES

### 6.1 Root Family

```text
Kasdho
├── Karni (A) 01
└── Ginten (A) 02
```

Pasangan Kasdho ber-role M dengan kode `M1`, `M2`, dan seterusnya.

### 6.2 Bloodline Descendants

```text
Karni (A) 01
├── Ngateni (A) 01-01
└── Ponimah (A) 01-02
```

### 6.3 Spouses

```text
Karni (A) 01
└── Iman (M) 01-M1
```

- Pasangan ditampilkan di sebelah anggota terkait, bukan sebagai node orang tua atau anak.
- Nomor kode mengikuti urutan pernikahan anchor, bukan urutan input. Nomor boleh melompat.
- Menantu yang menikah dengan beberapa anggota A memiliki satu identitas dan satu kode. Anchor default adalah pernikahan paling awal dan dapat diubah admin. Pada pernikahan lain ia tampil sebagai tautan.

### 6.4 Marriage Between Two Bloodline Descendants

```text
Ngateni (A) 01-01   menikah dengan   Musnah (A) 02-01
```

- Keduanya tetap berstatus A dan memiliki kode masing-masing.
- Keduanya tetap berada di cabang masing-masing. Tidak ada duplikasi.
- Admin memilih salah satu sebagai lineage parent.

Jika Ngateni dipilih:

```text
Ngateni (A) 01-01   [pasangan: tautan ke Musnah]
├── Anak 1 (A) 01-01-01
└── Anak 2 (A) 01-01-02

Musnah (A) 02-01    [pasangan: tautan ke Ngateni; anak: tautan]
```

- Anak tetap tercatat sebagai anak biologis keduanya, tetapi hanya tampil sekali.
- Semua anak pasangan ini mengikuti lineage parent yang sama.
- Generation anak = generation lineage parent + 1, juga bila kedua orang tua berbeda generasi.
- Mengubah lineage parent memindahkan seluruh anak pasangan tersebut. Admin meninjau urutan anak agar tidak bentrok di cabang tujuan.

### 6.5 Lineage Parent

- Harus orang tua ber-role A. Menantu tidak dapat menjadi lineage parent.
- Jika kedua orang tua A, admin memilih; tidak otomatis ayah atau ibu.
- Jika tidak ada orang tua A, tidak ada lineage parent dan anak tidak mendapat kode.
- Mengubah lineage parent dapat mengubah kode anak dan keturunannya.

### 6.6 Adopted Children

- Anak angkat ditampilkan di cabang orang tua angkat dengan penanda adopsi.
- Anak angkat tidak mendapat role A, Family Code, atau generation karena adopsi.
- Orang tua biologis yang tidak diketahui tidak boleh dibuat-buat.
- Anak angkat yang juga keturunan biologis Kasdho tetap A, dengan kode dan posisi mengikuti garis biologis.
- Anak angkat yang menikah dengan anggota A, termasuk saudara angkatnya, menjadi M. Anak mereka berstatus A mengikuti orang tua yang A.
- Keturunan anak angkat dengan pasangan bukan A tidak mendapat role atau kode. Mereka tetap tampil di bawahnya.
- Adopsi yang dibatalkan diberi status `ended`. Riwayatnya terlihat oleh admin, tidak oleh publik.

### 6.7 No Duplicate Person Nodes

Setiap orang punya satu posisi utama, dengan prioritas:

1. Cabang lineage parent biologis.
2. Untuk menantu: di sebelah anchor.
3. Cabang orang tua angkat yang dipilih.
4. Di bawah orang tua biologis pertama (misalnya anak bawaan menantu).

Hubungan lain ditampilkan sebagai tautan, bukan salinan orang.

---

## 7. FAMILY CODE SPECIFICATION

### 7.1 Format

- Root: tanpa kode.
- Keturunan darah: `01`, `01-01`, `01-01-01`, dan seterusnya.

### 7.2 Spouse Code

```text
[Family Code anchor]-M[N]     contoh: 01-M1, 01-01-M2
M[N]                          pasangan root
```

Spouse code tidak dipakai sebagai prefix kode anak.

### 7.3 Child Code Generation

```text
generateChildCode(lineageParent, childOrder):
    if childOrder is null: return null
    suffix = pad2(childOrder)
    if lineageParent is root: return suffix
    if lineageParent.code is null: return null
    return lineageParent.code + "-" + suffix
```

### 7.4 Automatic and Manual Modes

- `auto`: dihitung sistem dan dapat dihitung ulang.
- `manual`: ditentukan admin, mengikuti pola kode, tidak ditimpa diam-diam, dan menjadi anchor bagi generasi di bawahnya serta kode pasangannya.
- Jika kode manual bertabrakan, penyimpanan ditolak sampai admin memperbaikinya.

### 7.5 Recursive Code Regeneration

```text
Sebelum                    Sesudah
Karni        01            Karni        03
Iman         01-M1         Iman         03-M1
Ngateni      01-01         Ngateni      03-01
Anak         01-01-01      Anak         03-01-01
```

1. Sistem menghitung ulang role, keturunan, lalu pasangan.
2. Kode auto keturunan dan pasangan dihitung ulang; kode manual dipertahankan.
3. Sistem memeriksa konflik dan menampilkan preview.
4. Setelah konfirmasi, semua perubahan disimpan dalam satu transaksi dan dicatat di `code_history`.

Menukar urutan dua anak harus dapat dilakukan dalam satu transaksi.

### 7.6 Child Order

- Ditentukan admin dari informasi narasumber, bukan dari waktu input.
- Unik per lineage parent, termasuk anak dari pernikahan yang berbeda.
- Jika belum diketahui, dikosongkan dan ditandai belum terverifikasi. Anak belum mendapat kode.
- Jika hanya perkiraan, diisi dengan status `unverified`.
- Sistem tidak boleh mengarang urutan kelahiran.

### 7.7 Generation

- Root: 0.
- Keturunan darah: generation lineage parent + 1.
- Menantu: sama dengan anchor.
- Role NULL: tidak memiliki generation.

---

## 8. PUBLIC WEBSITE FUNCTIONAL REQUIREMENTS

### 8.1 Family Tree

- Menampilkan root pada awal tampilan.
- Expand dan collapse cabang.
- Menampilkan pasangan di sebelah anggota terkait.
- Menampilkan Family Code, penanda A/M, Alm, dan adopsi.
- Menampilkan tautan untuk hubungan di luar posisi utama.
- Menghindari duplikasi anggota.

### 8.2 Search

Berdasarkan nama lengkap dan Family Code. Hasil mengarah ke posisi utama anggota.

### 8.3 Member Detail

Nama, display name, Family Code, role, kota jika tersedia, status meninggal, orang tua biologis, orang tua angkat, pasangan, anak biologis, dan anak angkat.

### 8.4 Deceased Archive

Anggota meninggal tetap berada pada posisi silsilahnya dan ditandai `(Alm)`.

### 8.5 Public CSV Export

Kolom eksplisit: `public_id`, `family_code`, `full_name`, `display_name`, `city`, `is_deceased`, `generation`. Data internal dan sensitif tidak ikut diekspor.

---

## 9. ADMIN APPLICATION FUNCTIONAL REQUIREMENTS

### 9.1 Dashboard

Jumlah anggota, keturunan darah, menantu, anggota tanpa role, anggota meninggal, data belum terverifikasi, dan keturunan yang belum mendapat kode.

### 9.2 Person Management

Admin dapat menambah, mengedit, mengubah status meninggal dan kota. Penghapusan ditolak selama orang tersebut masih memiliki relasi.

### 9.3 Relationship Management

- Mengelola kelompok orang tua, anak biologis, dan lineage parent.
- Mengatur urutan anak.
- Mengelola adopsi dan orang tua angkat penentu posisi.
- Mengelola pernikahan, urutannya, statusnya, dan anchor menantu.

### 9.4 Family Code Management

Mode otomatis dan manual, preview perubahan kode dan role, daftar konflik, dan konfirmasi regenerasi.

### 9.5 Data Validation

- Nama tidak boleh kosong.
- Family Code tidak boleh duplikat.
- Gabungan hubungan biologis dan adopsi tidak boleh membentuk siklus.
- Seseorang tidak boleh menjadi orang tua atau pasangan dirinya sendiri.
- Satu anak hanya berada di satu kelompok orang tua biologis.
- Root tidak boleh memiliki orang tua.
- Lineage parent dan anchor harus memenuhi syarat role.
- Urutan anak unik per lineage parent; urutan pernikahan unik per orang.
- Semua referensi harus mengarah ke anggota yang tersedia.

---

## 10. CSV IMPORT AND EXPORT SPECIFICATION

### 10.1 Import Modes

**Single CSV** — hanya untuk data dasar.

```csv
id,family_code,full_name,city
101,01,Karni,Sidoarjo
102,01-M1,Iman,Surabaya
103,01-01,Ngateni,Sidoarjo
```

Kode hanya dipakai untuk mengusulkan relasi (`01-01` anak dari `01`, `01-M1` pasangan `01`). Orang tua kedua, adopsi, dan status pernikahan tidak dapat diketahui dari format ini. Usulan harus dikonfirmasi admin di preview.

**Multiple CSV** — format lengkap.

| File               | Kolom                                                                                                                           |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| `persons.csv`      | id, family_code, full_name, city, family_role, is_deceased, code_mode                                                           |
| `parent_child.csv` | parent_id, child_id, relationship_type, is_lineage_parent, child_order, verification_status, adoption_status, is_display_parent |
| `marriages.csv`    | person_1_id, person_2_id, person_1_order, person_2_order, marriage_date, divorce_date, status, code_anchor_person_id            |

Pemetaan `parent_child.csv`:

- Baris `biological` dengan `child_id` sama digabung menjadi satu kelompok orang tua. `is_lineage_parent` menjadi `lineage_parent_id`.
- `child_order` dan `verification_status` pada baris ayah dan ibu harus sama.
- Baris `adoptive` masuk ke `adoptions`. `child_order` menjadi `display_order`.

`family_role` pada file hanya dipakai untuk pengecekan; selisih dengan hasil hitung sistem ditampilkan sebagai warning.

### 10.2 Import Process

Pilih file, baca, preview, validasi, tampilkan error dan warning, konfirmasi, simpan dalam satu transaksi, rollback jika gagal.

### 10.3 Validation

Duplikasi ID atau Family Code, nama kosong, format tidak valid, referensi tidak ditemukan, siklus, urutan anak duplikat, lebih dari dua orang tua biologis, lineage parent tidak valid, pernikahan duplikat, anchor ganda, dan status tidak valid.

### 10.4 Export

Admin dapat mengekspor data lengkap untuk backup. Public export dibatasi sesuai 8.5.

---

## 11. PRIVACY AND SECURITY REQUIREMENTS

### 11.1 Public Data

Nama, penanda A/M dan Alm, Family Code, generation, hubungan keluarga (termasuk adopsi aktif), dan kota secara opsional.

### 11.2 Private Data

Alamat lengkap, tanggal lahir, tanggal meninggal, dan catatan pribadi tidak disimpan. Tanggal nikah dan cerai, riwayat kode, serta status verifikasi tidak ditampilkan ke publik.

### 11.3 Database Access

- RLS aktif di semua tabel.
- Public website hanya boleh `SELECT` pada view publik.
- Credential admin hanya disimpan di backend.

### 11.4 API Security

Bind ke localhost, CORS dibatasi, secret tidak disimpan di repository, koneksi SSL, endpoint publik tidak memberi akses operasi admin.

### 11.5 Data Integrity

Perubahan relasi dan Family Code bersifat transaksional. Jika validasi gagal, tidak ada perubahan yang tersimpan sebagian.

---

## 12. UI/UX REQUIREMENTS

### 12.1 Public Website Pages

Home/Family Tree, Search Results, Member Detail, Deceased Archive, About Family Archive.

### 12.2 Admin Pages

Dashboard, Members, Member Form, Relationship Management, Family Tree Preview, Family Code Management, CSV Import, CSV Export, Settings.

### 12.3 Family Tree Interaction

Expand/collapse, navigasi cabang, pencarian, fokus ke anggota, detail, dan lompat lewat tautan relasi. Zoom, drag, filter generasi, dan kembali ke root dipertimbangkan saat implementasi.

---

## 13. ACCEPTANCE CRITERIA

### 13.1 Public Website

- Dapat dibuka tanpa login; tree dapat ditampilkan, dibuka, dan ditutup.
- Anggota dapat dicari berdasarkan nama dan kode, dan detailnya dapat dilihat.
- Anggota meninggal ditandai `(Alm)`.
- Setiap orang hanya muncul satu kali.
- CSV publik dapat diunduh.
- Data yang tidak diizinkan tidak dapat diambil, juga lewat query langsung ke Supabase.

### 13.2 Admin Application

- Admin dapat mengelola anggota, orang tua-anak, adopsi, pernikahan, lineage parent, dan Family Code.
- Perubahan kode dapat dipreview; kode manual tidak ditimpa diam-diam; konflik terdeteksi sebelum commit.
- CSV dapat diimpor dan diekspor; import gagal tidak meninggalkan perubahan parsial.
- Relasi yang tidak valid ditolak.

### 13.3 Skenario Uji Wajib

1. Dua keturunan A menikah: tanpa suffix M, anak tampil sekali.
2. Anak angkat tidak mendapat (M), kode, atau generation.
3. Keponakan yang diangkat tetap A dengan kode garis biologis.
4. Anak angkat menikah dengan saudara angkat: menjadi M, anaknya A.
5. Anak dari dua pernikahan satu lineage parent tidak mendapat urutan sama.
6. Mengubah `01` menjadi `03` ikut mengubah `01-M1` dan seluruh keturunan auto.
7. Menukar urutan dua anak berhasil dalam satu transaksi.
8. Turun ranjang: menantu tetap satu identitas dan satu kode.
9. Pasangan root mendapat `M1`; anak root tetap `01`.

---

## 14. OPEN QUESTIONS AND FUTURE CONSIDERATIONS

### 14.1 Sudah Diputuskan di v1.1

- Pasangan root memakai `M[N]`.
- Menantu dengan beberapa pasangan A memakai satu anchor.
- Kode manual yang bertabrakan menolak penyimpanan.
- Perubahan urutan anak memicu regenerasi lewat preview.
- Orang tua biologis tunggal diperbolehkan.
- Adopsi batal ditandai `ended`.
- Maksimal dua orang tua biologis; orang tua angkat dicatat terpisah.

### 14.2 Masih Terbuka

- Apakah kota selalu boleh ditampilkan atau harus dengan persetujuan.
- Apakah nama anggota yang masih hidup ditampilkan secara default.
- Apakah status adopsi boleh tampil ke publik atau perlu persetujuan keluarga.
- Apakah diperlukan mekanisme permintaan koreksi atau penyembunyian.
- Strategi backup otomatis dan pemulihan database.
- Admin tambahan dan audit selain Family Code.

### 14.3 Future Enhancements

Foto anggota, arsip dokumen, timeline sejarah, multi-admin, audit log lengkap, advanced search, export PDF, dan import dari sumber digital lain.

---

## 15. DEVELOPMENT PRINCIPLES

1. **Database First** — struktur dan integritas dirancang sebelum fitur kompleks.
2. **Identity Stability** — ID permanen tidak bergantung pada Family Code.
3. **Relationship Accuracy** — biologis, adopsi, dan pernikahan disimpan terpisah.
4. **No Duplicate Identity** — satu orang, satu identitas.
5. **Transactional Updates** — perubahan penting bersifat atomic.
6. **Privacy by Design** — data publik dibatasi sejak database dan query.
7. **MVP Simplicity** — fokus pada visualisasi, anggota, relasi, dan Family Code.

---

## 16. DOCUMENT STATUS

PRD versi 1.1. Perubahan dari 1.0: role tiga nilai, pemisahan adopsi, aturan pasangan dan anchor, regenerasi kode pasangan, kasus pernikahan sesama keturunan, dan akses publik lewat view.

Perubahan aturan bisnis utama harus dicatat dan disepakati sebelum diterapkan.

**End of Document — PRD v1.1**

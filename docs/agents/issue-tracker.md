# Issue tracker: Markdown Lokal (.scratch/) + GitHub Issues

Penunjuk ke konfigurasi induk ekosistem: `/home/zulfikriyahya/Dev/APP/docs/agents/issue-tracker.md`. Baca berkas induk itu untuk konvensi lengkap (tiket, perintah `gh`, wayfinding).

Ringkas untuk repo `zedlabs-android`:

- Spesifikasi fitur disimpan di `.scratch/<feature-slug>/spec.md` di akar repo ini dan ikut di-commit.
- Tiket kerja dibuat di **GitHub Issues** repo ini (`gh issue create`) sebagai sumber kebenaran status, label, dan diskusi, sekaligus dicatat ringkas + tautan `GitHub: #<nomor>` di `.scratch/<feature-slug>/issues/<NN>-<slug>.md`.
- Pekerjaan lintas layanan disimpan di `/home/zulfikriyahya/Dev/APP/.scratch/`, lalu ringkasannya dicatat di `.scratch/` repo ini dan dibuatkan GitHub Issue pada tiap repo terdampak.

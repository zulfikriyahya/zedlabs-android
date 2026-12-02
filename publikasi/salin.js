const statusSalin = document.querySelector('#status-salin');

for (const tombol of document.querySelectorAll('button[data-perintah]')) {
  tombol.addEventListener('click', async () => {
    const kolom = document.getElementById(tombol.dataset.perintah);
    try {
      await navigator.clipboard.writeText(kolom.value);
      tombol.textContent = 'Tersalin';
      statusSalin.textContent = 'Perintah disalin.';
    } catch {
      kolom.focus();
      kolom.select();
      statusSalin.textContent = 'Salin teks yang dipilih.';
    }
  });
  tombol.addEventListener('blur', () => {
    tombol.textContent = 'Salin perintah';
  });
}

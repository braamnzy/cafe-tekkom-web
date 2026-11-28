export function formatRupiah(angka) {
  const nilai = Number(angka) || 0;
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  }).format(nilai);
}

export function formatTanggal(tanggalStr) {
  if (!tanggalStr) return "-";
  const date = new Date(tanggalStr);
  if (Number.isNaN(date.getTime())) return tanggalStr;
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}
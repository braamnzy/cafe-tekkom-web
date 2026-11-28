import { useEffect, useState } from "react";
import { useAuth } from "../context/AuthContext";
import { api } from "../api/client";
import DataTable from "../components/DataTable";
import FormField from "../components/FormField";
import Alert from "../components/Alert";
import Loading from "../components/Loading";
import { formatRupiah } from "../utils/format";

const kategoriList = [
  { value: "kopi", label: "Kopi" },
  { value: "non-kopi", label: "Non-Kopi" },
  { value: "makanan", label: "Makanan" },
  { value: "snack", label: "Snack" },
];

const initialForm = {
  nama: "",
  harga: "",
  kategori: "kopi",
};

const inputStyle =
  "w-full rounded-xl border border-stone-300 bg-white px-4 py-3 text-sm outline-none focus:border-amber-700 focus:ring-2 focus:ring-amber-100";

const categoryStyles = {
  kopi: "bg-amber-100 text-amber-900",
  "non-kopi": "bg-green-100 text-green-800",
  makanan: "bg-orange-100 text-orange-800",
  snack: "bg-yellow-100 text-yellow-800",
};

export default function Menu() {
  const { user } = useAuth();
  const isAdmin = user?.role === "admin";

  const [data, setData] = useState([]);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [total, setTotal] = useState(0);
  const [search, setSearch] = useState("");
  const [kategori, setKategori] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [alert, setAlert] = useState(null);
  const [refresh, setRefresh] = useState(0);

  const [modal, setModal] = useState(false);
  const [editId, setEditId] = useState(null);
  const [form, setForm] = useState(initialForm);
  const [errors, setErrors] = useState({});
  const [formError, setFormError] = useState("");
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState(false);

  // Mengambil data menu dari backend.
  useEffect(() => {
    let cancelled = false;

    async function fetchMenu() {
      setLoading(true);
      setError("");

      const params = new URLSearchParams({
        page: String(page),
        limit: String(limit),
        search: search.trim(),
        kategori,
      });

      try {
        const res = await api.get(`/menu?${params}`);

        if (cancelled) return;

        if (res.ok) {
          const rows = Array.isArray(res.body?.data) ? res.body.data : [];

          const totalData = res.body?.meta?.total ?? rows.length;
          const lastPage = Math.max(1, Math.ceil(totalData / limit));

          if (page > lastPage) {
            setPage(lastPage);
            return;
          }

          setData(rows);
          setTotal(totalData);
        } else {
          setData([]);
          setTotal(0);
          setError(res.body?.pesan || "Gagal mengambil data menu.");
        }
      } catch {
        if (!cancelled) {
          setData([]);
          setTotal(0);
          setError("Tidak dapat terhubung ke server.");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    fetchMenu();

    return () => {
      cancelled = true;
    };
  }, [page, limit, search, kategori, refresh]);

  function reloadData() {
    setRefresh((prev) => prev + 1);
  }

  function openCreate() {
    setEditId(null);
    setForm({ ...initialForm });
    setErrors({});
    setFormError("");
    setModal(true);
  }

  function openEdit(row) {
    setEditId(row.id);

    setForm({
      nama: row.nama,
      harga: String(row.harga),
      kategori: row.kategori,
    });

    setErrors({});
    setFormError("");
    setModal(true);
  }

  function closeModal() {
    if (saving) return;

    setModal(false);
    setErrors({});
    setFormError("");
  }

  function handleChange(e) {
    const { name, value } = e.target;

    setForm((prev) => ({
      ...prev,
      [name]: value,
    }));

    setErrors((prev) => ({
      ...prev,
      [name]: "",
    }));
  }

  // Menambahkan atau memperbarui menu.
  async function handleSubmit(e) {
    e.preventDefault();

    if (!isAdmin || saving) return;

    setErrors({});
    setFormError("");

    const validation = {};
    const harga = Number(form.harga);

    if (form.nama.trim().length < 2) {
      validation.nama = "Nama minimal 2 karakter.";
    }

    if (!Number.isFinite(harga) || harga <= 0) {
      validation.harga = "Harga harus lebih besar dari 0.";
    }

    if (!kategoriList.some((item) => item.value === form.kategori)) {
      validation.kategori = "Kategori tidak valid.";
    }

    if (Object.keys(validation).length > 0) {
      setErrors(validation);
      return;
    }

    const payload = {
      nama: form.nama.trim(),
      harga,
      kategori: form.kategori,
    };

    setSaving(true);

    try {
      const res =
        editId !== null
          ? await api.put(`/menu/${editId}`, payload)
          : await api.post("/menu", payload);

      if (res.ok) {
        setModal(false);

        setAlert({
          type: "success",
          message:
            editId !== null
              ? "Menu berhasil diperbarui."
              : "Menu berhasil ditambahkan.",
        });

        if (editId === null) {
          setPage(1);
        }

        reloadData();
      } else {
        setErrors(res.body?.errors || {});
        setFormError(res.body?.pesan || "Gagal menyimpan menu.");
      }
    } catch {
      setFormError("Terjadi kesalahan saat menyimpan menu.");
    } finally {
      setSaving(false);
    }
  }

  // Menghapus menu setelah konfirmasi admin.
  async function handleDelete(row) {
    if (!isAdmin || deleting) return;

    const confirmed = window.confirm(
      `Yakin ingin menghapus menu "${row.nama}"?`,
    );

    if (!confirmed) return;

    setDeleting(true);

    try {
      const res = await api.delete(`/menu/${row.id}`);

      if (res.ok) {
        setAlert({
          type: "success",
          message: "Menu berhasil dihapus.",
        });

        reloadData();
      } else {
        setAlert({
          type: "error",
          message: res.body?.pesan || "Gagal menghapus menu.",
        });
      }
    } catch {
      setAlert({
        type: "error",
        message: "Terjadi kesalahan saat menghapus menu.",
      });
    } finally {
      setDeleting(false);
    }
  }

  const columns = [
    {
      key: "nama",
      label: "Nama Menu",
      render: (row) => (
        <span className="font-semibold text-stone-800">{row.nama}</span>
      ),
    },
    {
      key: "harga",
      label: "Harga",
      render: (row) => formatRupiah(row.harga),
    },
    {
      key: "kategori",
      label: "Kategori",
      render: (row) => (
        <span
          className={`inline-block rounded-full px-3 py-1 text-xs font-medium ${
            categoryStyles[row.kategori] || "bg-stone-100 text-stone-700"
          }`}
        >
          {kategoriList.find((item) => item.value === row.kategori)?.label ||
            row.kategori}
        </span>
      ),
    },
  ];

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-bold tracking-widest text-amber-800">
          KAFE TEKKOM / MENU
        </p>

        <h1 className="mt-2 text-3xl font-bold text-stone-900">
          {isAdmin ? "Kelola Menu" : "Daftar Menu"}
        </h1>

        <p className="mt-2 text-sm text-stone-500">
          {isAdmin
            ? "Kelola seluruh makanan dan minuman yang tersedia."
            : "Temukan makanan dan minuman favoritmu."}
        </p>
      </div>

      <section className="rounded-2xl bg-[#39271e] p-6 text-white">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <p className="text-sm text-stone-300">Total menu sesuai filter</p>

            <p className="mt-2 text-4xl font-bold">
              {loading || error ? "-" : total}
            </p>
          </div>

          {isAdmin && (
            <button
              type="button"
              onClick={openCreate}
              className="rounded-xl bg-[#d8b997] px-5 py-3 text-sm font-semibold text-[#39271e] hover:bg-amber-200"
            >
              + Tambah Menu
            </button>
          )}
        </div>
      </section>

      {alert && (
        <Alert
          type={alert.type}
          message={alert.message}
          onClose={() => setAlert(null)}
        />
      )}

      <section className="rounded-2xl border border-stone-200 bg-white p-5 shadow-sm">
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <label className="mb-2 block text-sm font-medium text-stone-700">
              Cari menu
            </label>

            <input
              type="search"
              aria-label="Cari menu"
              value={search}
              placeholder="Masukkan nama menu..."
              className={inputStyle}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
          </div>

          <div>
            <label className="mb-2 block text-sm font-medium text-stone-700">
              Kategori
            </label>

            <select
              aria-label="Filter kategori"
              value={kategori}
              className={inputStyle}
              onChange={(e) => {
                setKategori(e.target.value);
                setPage(1);
              }}
            >
              <option value="">Semua kategori</option>

              {kategoriList.map((item) => (
                <option key={item.value} value={item.value}>
                  {item.label}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="mb-2 block text-sm font-medium text-stone-700">
              Data per halaman
            </label>

            <select
              aria-label="Data per halaman"
              value={limit}
              className={inputStyle}
              onChange={(e) => {
                setLimit(Number(e.target.value));
                setPage(1);
              }}
            >
              <option value={5}>5 data</option>
              <option value={10}>10 data</option>
              <option value={25}>25 data</option>
              <option value={50}>50 data</option>
            </select>
          </div>
        </div>

        <button
          type="button"
          onClick={() => {
            setSearch("");
            setKategori("");
            setLimit(10);
            setPage(1);
          }}
          className="mt-4 text-sm font-medium text-amber-800 hover:underline"
        >
          Reset filter
        </button>
      </section>

      {loading ? (
        <Loading text="Memuat daftar menu..." />
      ) : error ? (
        <section className="rounded-xl bg-white p-5">
          <Alert type="error" message={error} />

          <button
            type="button"
            onClick={reloadData}
            className="text-sm font-semibold text-amber-800 hover:underline"
          >
            Coba lagi
          </button>
        </section>
      ) : (
        <section>
          <p className="mb-3 text-sm text-stone-500">
            Menampilkan {total === 0 ? 0 : (page - 1) * limit + 1}
            {" - "}
            {Math.min((page - 1) * limit + data.length, total)}
            {" dari "}
            {total} menu
          </p>

          <DataTable
            columns={columns}
            data={data}
            page={page}
            totalPages={Math.max(1, Math.ceil(total / limit))}
            onPageChange={setPage}
            onEdit={isAdmin && !deleting ? openEdit : undefined}
            onDelete={isAdmin && !deleting ? handleDelete : undefined}
          />
        </section>
      )}

      {modal && isAdmin && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
          <section
            role="dialog"
            aria-modal="true"
            aria-labelledby="menu-modal-title"
            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-2xl"
          >
            <div className="mb-6 flex items-center justify-between">
              <h2
                id="menu-modal-title"
                className="text-xl font-bold text-stone-900"
              >
                {editId !== null ? "Edit Menu" : "Tambah Menu"}
              </h2>

              <button
                type="button"
                onClick={closeModal}
                disabled={saving}
                aria-label="Tutup modal"
                className="text-2xl text-stone-500 hover:text-stone-900"
              >
                ×
              </button>
            </div>

            <Alert type="error" message={formError} />

            <form onSubmit={handleSubmit}>
              <FormField label="Nama menu" error={errors.nama}>
                <input
                  type="text"
                  name="nama"
                  aria-label="Nama menu"
                  value={form.nama}
                  onChange={handleChange}
                  className={inputStyle}
                  placeholder="Contoh: Kopi Susu"
                  required
                />
              </FormField>

              <FormField label="Harga (Rp)" error={errors.harga}>
                <input
                  type="number"
                  name="harga"
                  aria-label="Harga menu"
                  value={form.harga}
                  onChange={handleChange}
                  className={inputStyle}
                  placeholder="25000"
                  min="0.01"
                  step="0.01"
                  required
                />
              </FormField>

              <FormField label="Kategori" error={errors.kategori}>
                <select
                  name="kategori"
                  aria-label="Kategori menu"
                  value={form.kategori}
                  onChange={handleChange}
                  className={inputStyle}
                  required
                >
                  {kategoriList.map((item) => (
                    <option key={item.value} value={item.value}>
                      {item.label}
                    </option>
                  ))}
                </select>
              </FormField>

              <div className="mt-6 flex justify-end gap-3">
                <button
                  type="button"
                  disabled={saving}
                  onClick={closeModal}
                  className="rounded-xl border border-stone-300 px-5 py-3 text-sm font-medium text-stone-700 hover:bg-stone-100"
                >
                  Batal
                </button>

                <button
                  type="submit"
                  disabled={saving}
                  className="rounded-xl bg-[#65432f] px-5 py-3 text-sm font-semibold text-white hover:bg-[#493022] disabled:opacity-50"
                >
                  {saving ? "Menyimpan..." : "Simpan Menu"}
                </button>
              </div>
            </form>
          </section>
        </div>
      )}
    </div>
  );
}

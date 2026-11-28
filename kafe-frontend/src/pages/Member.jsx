import { useEffect, useState } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { api } from "../api/client";
import DataTable from "../components/DataTable";
import FormField from "../components/FormField";
import Alert from "../components/Alert";
import Loading from "../components/Loading";

const initialForm = {
  nama: "",
  telepon: "",
  diskon: "0",
  aktif: true,
};

const inputStyle =
  "w-full rounded-xl border border-stone-300 bg-white px-4 py-3 text-sm outline-none focus:border-amber-700 focus:ring-2 focus:ring-amber-100";

export default function Member() {
  const { user } = useAuth();
  const isAdmin = user?.role === "admin";

  const [data, setData] = useState([]);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [total, setTotal] = useState(0);
  const [search, setSearch] = useState("");
  const [aktif, setAktif] = useState("");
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

  // Mengambil daftar member dari backend.
  useEffect(() => {
    if (!isAdmin) return;

    let cancelled = false;

    async function fetchMembers() {
      setLoading(true);
      setError("");

      const params = new URLSearchParams({
        page: String(page),
        limit: String(limit),
        search: search.trim(),
        aktif,
      });

      try {
        const res = await api.get(`/member?${params}`);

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
          setError(res.body?.pesan || "Gagal mengambil data member.");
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

    fetchMembers();

    return () => {
      cancelled = true;
    };
  }, [page, limit, search, aktif, refresh, isAdmin]);

  function reloadData() {
    setRefresh((prev) => prev + 1);
  }

  // Membuka form tambah member.
  function openCreate() {
    setEditId(null);
    setForm({ ...initialForm });
    setErrors({});
    setFormError("");
    setModal(true);
  }

  // Membuka form edit dengan data sebelumnya.
  function openEdit(row) {
    setEditId(row.id);

    setForm({
      nama: row.nama,
      telepon: row.telepon,
      diskon: String(row.diskon),
      aktif: row.aktif,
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
    const { name, value, type, checked } = e.target;

    setForm((prev) => ({
      ...prev,
      [name]: type === "checkbox" ? checked : value,
    }));

    setErrors((prev) => ({
      ...prev,
      [name]: "",
    }));
  }

  // Menambahkan atau memperbarui member.
  async function handleSubmit(e) {
    e.preventDefault();

    if (!isAdmin || saving) return;

    setErrors({});
    setFormError("");

    const validation = {};
    const nama = form.nama.trim();
    const telepon = form.telepon.trim();
    const diskon = Number(form.diskon);

    if (nama.length < 2) {
      validation.nama = "Nama minimal 2 karakter.";
    }

    if (telepon.length < 8 || telepon.length > 15) {
      validation.telepon = "Nomor telepon harus terdiri dari 8–15 karakter.";
    }

    if (
      form.diskon.trim() === "" ||
      !Number.isInteger(diskon) ||
      diskon < 0 ||
      diskon > 100
    ) {
      validation.diskon = "Diskon harus berupa bilangan bulat antara 0–100%.";
    }

    if (Object.keys(validation).length > 0) {
      setErrors(validation);
      return;
    }

    const payload = {
      nama,
      telepon,
      diskon,
      aktif: form.aktif,
    };

    setSaving(true);

    try {
      const res =
        editId !== null
          ? await api.put(`/member/${editId}`, payload)
          : await api.post("/member", payload);

      if (res.ok) {
        setModal(false);

        setAlert({
          type: "success",
          message:
            editId !== null
              ? "Member berhasil diperbarui."
              : "Member berhasil ditambahkan.",
        });

        if (editId === null) {
          setPage(1);
        }

        reloadData();
      } else if (res.status === 409) {
        setErrors({
          telepon: "Nomor telepon sudah terdaftar.",
        });

        setFormError("Gunakan nomor telepon yang berbeda.");
      } else {
        setErrors(res.body?.errors || {});
        setFormError(res.body?.pesan || "Gagal menyimpan member.");
      }
    } catch {
      setFormError("Terjadi kesalahan saat menyimpan member.");
    } finally {
      setSaving(false);
    }
  }

  // Menghapus member setelah konfirmasi.
  async function handleDelete(row) {
    if (!isAdmin || deleting) return;

    const confirmed = window.confirm(
      `Yakin ingin menghapus member "${row.nama}"?`,
    );

    if (!confirmed) return;

    setDeleting(true);

    try {
      const res = await api.delete(`/member/${row.id}`);

      if (res.ok) {
        setAlert({
          type: "success",
          message: "Member berhasil dihapus.",
        });

        reloadData();
      } else {
        setAlert({
          type: "error",
          message: res.body?.pesan || "Gagal menghapus member.",
        });
      }
    } catch {
      setAlert({
        type: "error",
        message: "Terjadi kesalahan saat menghapus member.",
      });
    } finally {
      setDeleting(false);
    }
  }

  const columns = [
    {
      key: "nama",
      label: "Nama Member",
      render: (row) => (
        <span className="font-semibold text-stone-800">{row.nama}</span>
      ),
    },
    {
      key: "telepon",
      label: "Nomor Telepon",
    },
    {
      key: "diskon",
      label: "Diskon",
      render: (row) => (
        <span className="rounded-full bg-amber-100 px-3 py-1 text-xs font-semibold text-amber-900">
          {row.diskon}%
        </span>
      ),
    },
    {
      key: "aktif",
      label: "Status",
      render: (row) => (
        <span
          className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-xs font-medium ${
            row.aktif
              ? "bg-green-100 text-green-800"
              : "bg-stone-100 text-stone-600"
          }`}
        >
          <span
            className={`h-2 w-2 rounded-full ${
              row.aktif ? "bg-green-500" : "bg-stone-400"
            }`}
          />

          {row.aktif ? "Aktif" : "Tidak Aktif"}
        </span>
      ),
    },
  ];

  // Halaman member hanya boleh diakses admin.
  if (!isAdmin) {
    return <Navigate to="/" replace />;
  }

  return (
    <div className="space-y-6">
      <div>
        <p className="text-xs font-bold tracking-widest text-amber-800">
          KAFE TEKKOM / MEMBER
        </p>

        <h1 className="mt-2 text-3xl font-bold text-stone-900">
          Kelola Member
        </h1>

        <p className="mt-2 text-sm text-stone-500">
          Kelola keanggotaan pelanggan, status aktif, dan diskon khusus member.
        </p>
      </div>

      <section className="rounded-2xl bg-[#39271e] p-6 text-white">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div>
            <p className="text-sm text-stone-300">Total member sesuai filter</p>

            <p className="mt-2 text-4xl font-bold">
              {loading || error ? "-" : total}
            </p>
          </div>

          <button
            type="button"
            onClick={openCreate}
            className="rounded-xl bg-[#d8b997] px-5 py-3 text-sm font-semibold text-[#39271e] hover:bg-amber-200"
          >
            + Tambah Member
          </button>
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
              Cari member
            </label>

            <input
              type="search"
              aria-label="Cari member"
              value={search}
              placeholder="Cari nama atau nomor telepon..."
              className={inputStyle}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
          </div>

          <div>
            <label className="mb-2 block text-sm font-medium text-stone-700">
              Status member
            </label>

            <select
              aria-label="Filter status member"
              value={aktif}
              className={inputStyle}
              onChange={(e) => {
                setAktif(e.target.value);
                setPage(1);
              }}
            >
              <option value="">Semua status</option>
              <option value="true">Aktif</option>
              <option value="false">Tidak Aktif</option>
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
            setAktif("");
            setLimit(10);
            setPage(1);
          }}
          className="mt-4 text-sm font-medium text-amber-800 hover:underline"
        >
          Reset filter
        </button>
      </section>

      {loading ? (
        <Loading text="Memuat daftar member..." />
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
            {total} member
          </p>

          <DataTable
            columns={columns}
            data={data}
            page={page}
            totalPages={Math.max(1, Math.ceil(total / limit))}
            onPageChange={setPage}
            onEdit={deleting ? undefined : openEdit}
            onDelete={deleting ? undefined : handleDelete}
          />
        </section>
      )}

      <div className="rounded-xl border border-amber-200 bg-amber-50 p-4">
        <h3 className="text-sm font-semibold text-amber-900">
          Ketentuan diskon member
        </h3>

        <p className="mt-1 text-sm leading-relaxed text-amber-800">
          Diskon member berlaku untuk member berstatus aktif. Besarnya diskon
          dapat diatur dari 0% sampai 100%. Perhitungan diskon pesanan dilakukan
          oleh backend.
        </p>
      </div>

      {modal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
          <section
            role="dialog"
            aria-modal="true"
            aria-labelledby="member-modal-title"
            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-2xl"
          >
            <div className="mb-6 flex items-center justify-between">
              <h2
                id="member-modal-title"
                className="text-xl font-bold text-stone-900"
              >
                {editId !== null ? "Edit Member" : "Tambah Member"}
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
              <FormField label="Nama lengkap" error={errors.nama}>
                <input
                  type="text"
                  name="nama"
                  aria-label="Nama lengkap"
                  value={form.nama}
                  onChange={handleChange}
                  className={inputStyle}
                  placeholder="Masukkan nama member"
                  required
                />
              </FormField>

              <FormField label="Nomor telepon" error={errors.telepon}>
                <input
                  type="tel"
                  name="telepon"
                  aria-label="Nomor telepon"
                  value={form.telepon}
                  onChange={handleChange}
                  className={inputStyle}
                  placeholder="Contoh: 081234567890"
                  minLength={8}
                  maxLength={15}
                  required
                />
              </FormField>

              <FormField label="Diskon (%)" error={errors.diskon}>
                <input
                  type="number"
                  name="diskon"
                  aria-label="Persentase diskon"
                  value={form.diskon}
                  onChange={handleChange}
                  className={inputStyle}
                  min={0}
                  max={100}
                  step={1}
                  required
                />

                <p className="mt-1 text-xs text-stone-500">
                  Masukkan diskon antara 0–100%.
                </p>
              </FormField>

              <FormField label="Status keanggotaan" error={errors.aktif}>
                <label className="flex cursor-pointer items-center gap-3 rounded-xl border border-stone-200 bg-stone-50 p-4">
                  <input
                    type="checkbox"
                    name="aktif"
                    checked={form.aktif}
                    onChange={handleChange}
                    className="h-5 w-5 accent-amber-800"
                  />

                  <div>
                    <p className="text-sm font-semibold text-stone-800">
                      Member Aktif
                    </p>

                    <p className="mt-1 text-xs text-stone-500">
                      Aktifkan agar member dapat memperoleh diskon.
                    </p>
                  </div>
                </label>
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
                  {saving ? "Menyimpan..." : "Simpan Member"}
                </button>
              </div>
            </form>
          </section>
        </div>
      )}
    </div>
  );
}

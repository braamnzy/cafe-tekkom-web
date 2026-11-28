import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import Alert from "../components/Alert";
import FormField from "../components/FormField";

const inputStyle =
  "w-full rounded-xl border border-stone-300 bg-stone-50 px-4 py-3 text-sm outline-none transition focus:border-amber-700 focus:ring-2 focus:ring-amber-100";

export default function Register() {
  const { user, register } = useAuth();
  const navigate = useNavigate();

  const [form, setForm] = useState({
    nama: "",
    email: "",
    password: "",
    konfirmasiPassword: "",
  });

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [errors, setErrors] = useState({});
  const [showPassword, setShowPassword] = useState(false);

  if (user) {
    return <Navigate to="/" replace />;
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

  async function handleSubmit(e) {
    e.preventDefault();

    setError("");
    setErrors({});

    const validation = {};

    if (form.nama.trim().length < 2) {
      validation.nama = "Nama minimal 2 karakter.";
    }

    if (form.password.length < 6) {
      validation.password = "Password minimal 6 karakter.";
    }

    if (form.password !== form.konfirmasiPassword) {
      validation.konfirmasiPassword = "Konfirmasi password tidak cocok.";
    }

    if (Object.keys(validation).length > 0) {
      setErrors(validation);
      return;
    }

    setLoading(true);

    try {
      const res = await register(
        form.nama.trim(),
        form.email.trim(),
        form.password,
      );

      if (res.ok && res.body?.data?.token) {
        navigate("/", { replace: true });
      } else {
        setErrors(res.body?.errors || {});
        setError(
          res.status === 0
            ? "Tidak dapat terhubung ke server."
            : res.body?.pesan || "Registrasi gagal.",
        );
      }
    } catch {
      setError("Terjadi kesalahan. Silakan coba kembali.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen bg-[#f5f0e8] p-4 sm:p-8 flex items-center justify-center">
      <div className="grid w-full max-w-5xl overflow-hidden rounded-3xl bg-white shadow-xl md:grid-cols-2">
        <section className="hidden flex-col justify-between bg-[#39271e] p-12 text-white md:flex">
          <div>
            <span className="text-4xl">☕</span>
            <p className="mt-5 text-xs font-semibold tracking-[0.3em] text-amber-300">
              KAFE TEKKOM
            </p>
          </div>

          <div>
            <h1 className="font-serif text-5xl leading-tight">
              Your coffee
              <br />
              journey starts here.
            </h1>
            <p className="mt-5 leading-relaxed text-stone-300">
              Buat akun dan temukan pengalaman memesan menu favorit yang lebih
              praktis.
            </p>
          </div>

          <p className="text-xs text-stone-400">
            Kafe Tekkom • Universitas Jenderal Soedirman
          </p>
        </section>

        <section className="px-7 py-10 sm:px-12">
          <p className="mb-3 text-sm font-bold tracking-widest text-amber-800">
            KAFE TEKKOM
          </p>

          <h2 className="text-3xl font-bold text-stone-900">Buat akun baru</h2>

          <p className="mb-6 mt-2 text-sm text-stone-500">
            Daftar untuk mulai memesan menu favoritmu.
          </p>

          <Alert type="error" message={error} onClose={() => setError("")} />

          <form onSubmit={handleSubmit}>
            <FormField label="Nama lengkap" error={errors.nama}>
              <input
                type="text"
                name="nama"
                aria-label="Nama lengkap"
                autoComplete="name"
                value={form.nama}
                onChange={handleChange}
                placeholder="Masukkan nama lengkap"
                className={inputStyle}
                required
              />
            </FormField>

            <FormField label="Email" error={errors.email}>
              <input
                type="email"
                name="email"
                aria-label="Email"
                autoComplete="email"
                value={form.email}
                onChange={handleChange}
                placeholder="nama@email.com"
                className={inputStyle}
                required
              />
            </FormField>

            <FormField label="Password" error={errors.password}>
              <div className="relative">
                <input
                  type={showPassword ? "text" : "password"}
                  name="password"
                  aria-label="Password"
                  autoComplete="new-password"
                  value={form.password}
                  onChange={handleChange}
                  placeholder="Minimal 6 karakter"
                  className={`${inputStyle} pr-24`}
                  required
                />

                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute inset-y-0 right-4 text-xs font-semibold text-amber-800"
                >
                  {showPassword ? "Sembunyikan" : "Lihat"}
                </button>
              </div>
            </FormField>

            <FormField
              label="Konfirmasi password"
              error={errors.konfirmasiPassword}
            >
              <input
                type={showPassword ? "text" : "password"}
                name="konfirmasiPassword"
                aria-label="Konfirmasi password"
                autoComplete="new-password"
                value={form.konfirmasiPassword}
                onChange={handleChange}
                placeholder="Ulangi password"
                className={inputStyle}
                required
              />
            </FormField>

            <button
              type="submit"
              disabled={loading}
              className="mt-3 w-full rounded-xl bg-[#65432f] py-3.5 font-semibold text-white transition hover:bg-[#493022] disabled:opacity-50"
            >
              {loading ? "Sedang mendaftar..." : "Daftar"}
            </button>
          </form>

          <p className="mt-6 text-center text-sm text-stone-500">
            Sudah punya akun?{" "}
            <Link
              to="/login"
              className="font-semibold text-amber-800 hover:underline"
            >
              Masuk sekarang
            </Link>
          </p>
        </section>
      </div>
    </main>
  );
}

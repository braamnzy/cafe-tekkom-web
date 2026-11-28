import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import Alert from "../components/Alert";
import FormField from "../components/FormField";

const inputStyle =
  "w-full rounded-xl border border-stone-300 bg-stone-50 px-4 py-3 text-sm outline-none transition focus:border-amber-700 focus:ring-2 focus:ring-amber-100";

export default function Login() {
  const { user, login } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [errors, setErrors] = useState({});

  if (user) {
    return <Navigate to="/" replace />;
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");
    setErrors({});
    setLoading(true);

    try {
      const res = await login(email.trim(), password);

      if (res.ok && res.body?.data?.token) {
        navigate("/", { replace: true });
      } else {
        setErrors(res.body?.errors || {});
        setError(
          res.status === 401
            ? "Email atau password salah."
            : res.status === 0
              ? "Tidak dapat terhubung ke server."
              : res.body?.pesan || "Login gagal.",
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
              Good coffee,
              <br />
              good moments.
            </h1>
            <p className="mt-5 leading-relaxed text-stone-300">
              Nikmati menu favoritmu dan pesan dengan lebih mudah melalui Kafe
              Tekkom.
            </p>
          </div>

          <p className="text-xs text-stone-400">
            Kafe Tekkom • Universitas Jenderal Soedirman
          </p>
        </section>

        <section className="px-7 py-12 sm:px-12">
          <p className="mb-3 text-sm font-bold tracking-widest text-amber-800">
            KAFE TEKKOM
          </p>

          <h2 className="text-3xl font-bold text-stone-900">Selamat datang!</h2>

          <p className="mb-8 mt-2 text-sm text-stone-500">
            Masuk untuk melanjutkan ke akunmu.
          </p>

          <Alert type="error" message={error} onClose={() => setError("")} />

          <form onSubmit={handleSubmit}>
            <FormField label="Email" error={errors.email}>
              <input
                type="email"
                aria-label="Email"
                autoComplete="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="nama@email.com"
                className={inputStyle}
                required
              />
            </FormField>

            <FormField label="Password" error={errors.password}>
              <div className="relative">
                <input
                  type={showPassword ? "text" : "password"}
                  aria-label="Password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Masukkan password"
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

            <button
              type="submit"
              disabled={loading}
              className="mt-3 w-full rounded-xl bg-[#65432f] py-3.5 font-semibold text-white transition hover:bg-[#493022] disabled:opacity-50"
            >
              {loading ? "Sedang masuk..." : "Masuk"}
            </button>
          </form>

          <p className="mt-7 text-center text-sm text-stone-500">
            Belum punya akun?{" "}
            <Link
              to="/register"
              className="font-semibold text-amber-800 hover:underline"
            >
              Daftar sekarang
            </Link>
          </p>
        </section>
      </div>
    </main>
  );
}

import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

export default function Profil() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);

  async function handleLogout() {
    setLoading(true);

    try {
      await logout();
      navigate("/login", { replace: true });
    } finally {
      setLoading(false);
    }
  }

  const initials = (user?.nama || "User")
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((name) => name[0].toUpperCase())
    .join("");

  const isAdmin = user?.role === "admin";

  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <div>
        <p className="text-xs font-bold tracking-widest text-amber-800">
          KAFE TEKKOM / AKUN
        </p>

        <h1 className="mt-2 text-3xl font-bold text-stone-900">Profil Saya</h1>

        <p className="mt-2 text-sm text-stone-500">
          Informasi akun yang kamu gunakan pada Kafe Tekkom.
        </p>
      </div>

      <section className="overflow-hidden rounded-2xl border border-stone-200 bg-white shadow-sm">
        <div className="bg-[#39271e] px-8 py-10 text-white">
          <div className="flex flex-wrap items-center gap-5">
            <div className="flex h-20 w-20 items-center justify-center rounded-full bg-[#d8b997] text-2xl font-bold text-[#39271e]">
              {initials}
            </div>

            <div>
              <h2 className="text-2xl font-semibold">{user?.nama || "-"}</h2>

              <p className="mt-1 text-sm text-stone-300">
                {user?.email || "-"}
              </p>

              <span className="mt-3 inline-block rounded-full bg-white/15 px-3 py-1 text-xs font-medium">
                {isAdmin ? "Administrator" : "Pelanggan"}
              </span>
            </div>
          </div>
        </div>

        <div className="space-y-6 p-8">
          <h3 className="text-lg font-semibold text-stone-800">
            Informasi pribadi
          </h3>

          <div className="grid gap-5 sm:grid-cols-2">
            <div className="rounded-xl bg-stone-50 p-4">
              <p className="text-xs text-stone-500">Nama lengkap</p>
              <p className="mt-2 font-medium text-stone-800 break-words">
                {user?.nama || "-"}
              </p>
            </div>

            <div className="rounded-xl bg-stone-50 p-4">
              <p className="text-xs text-stone-500">Alamat email</p>
              <p className="mt-2 font-medium text-stone-800 break-all">
                {user?.email || "-"}
              </p>
            </div>

            <div className="rounded-xl bg-stone-50 p-4">
              <p className="text-xs text-stone-500">ID pengguna</p>
              <p className="mt-2 font-medium text-stone-800">
                {user?.id ?? "-"}
              </p>
            </div>

            <div className="rounded-xl bg-stone-50 p-4">
              <p className="text-xs text-stone-500">Hak akses</p>
              <p className="mt-2 font-medium text-stone-800">
                {isAdmin ? "Administrator" : "Pelanggan"}
              </p>
            </div>
          </div>

          <div className="rounded-xl border border-amber-200 bg-amber-50 p-4">
            <h4 className="text-sm font-semibold text-amber-900">
              Informasi hak akses
            </h4>

            <p className="mt-1 text-sm leading-relaxed text-amber-800">
              {isAdmin
                ? "Kamu memiliki akses untuk mengelola menu, member, dan seluruh pesanan kafe."
                : "Kamu dapat melihat menu, membuat pesanan, dan melihat riwayat pesanan milikmu."}
            </p>
          </div>

          <div className="flex justify-end border-t border-stone-200 pt-6">
            <button
              type="button"
              onClick={handleLogout}
              disabled={loading}
              className="rounded-xl border border-red-200 px-6 py-3 text-sm font-semibold text-red-700 transition hover:bg-red-50 disabled:opacity-50"
            >
              {loading ? "Sedang keluar..." : "Keluar dari akun"}
            </button>
          </div>
        </div>
      </section>
    </div>
  );
}

import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { api } from "../api/client";

function StatCard({ label, value, description, symbol, to }) {
  return (
    <Link
      to={to}
      className="block rounded-2xl border border-stone-200 bg-white p-6 shadow-sm transition hover:-translate-y-1 hover:shadow-md"
    >
      <div className="flex items-center justify-between">
        <p className="text-sm font-medium text-stone-500">{label}</p>

        <span className="rounded-xl bg-[#f5f0e8] p-3 text-2xl">{symbol}</span>
      </div>

      <p className="mt-4 text-4xl font-bold text-[#39271e]">{value}</p>

      <p className="mt-3 text-xs text-stone-500">{description}</p>
    </Link>
  );
}

function QuickLink({ title, description, symbol, to }) {
  return (
    <Link
      to={to}
      className="flex items-center gap-4 rounded-xl border border-stone-200 bg-white p-5 transition hover:border-amber-500 hover:bg-amber-50"
    >
      <span className="text-2xl">{symbol}</span>

      <div className="flex-1">
        <h3 className="font-semibold text-stone-800">{title}</h3>
        <p className="mt-1 text-xs text-stone-500">{description}</p>
      </div>

      <span className="text-xl text-amber-800">→</span>
    </Link>
  );
}

export default function Dashboard() {
  const { user } = useAuth();
  const isAdmin = user?.role === "admin";

  const [stats, setStats] = useState({
    menu: null,
    member: null,
    pesanan: null,
  });

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);

  useEffect(() => {
    let cancelled = false;

    async function loadStats() {
      setLoading(true);
      setError(false);

      try {
        const requests = [
          api.get("/menu?page=1&limit=1"),
          api.get("/pesanan?page=1&limit=1"),
          isAdmin ? api.get("/member?page=1&limit=1") : Promise.resolve(null),
        ];

        const [menuRes, pesananRes, memberRes] = await Promise.all(requests);

        if (cancelled) return;

        setStats({
          menu: menuRes.ok ? (menuRes.body?.meta?.total ?? null) : null,

          pesanan: pesananRes.ok
            ? (pesananRes.body?.meta?.total ?? null)
            : null,

          member: memberRes?.ok ? (memberRes.body?.meta?.total ?? null) : null,
        });

        setError(!menuRes.ok || !pesananRes.ok || (isAdmin && !memberRes?.ok));
      } catch {
        if (!cancelled) {
          setError(true);
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    loadStats();

    return () => {
      cancelled = true;
    };
  }, [isAdmin]);

  function displayValue(value) {
    if (loading) return "...";
    return value ?? "-";
  }

  const today = new Intl.DateTimeFormat("id-ID", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(new Date());

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="text-xs font-bold tracking-widest text-amber-800">
            KAFE TEKKOM / DASHBOARD
          </p>

          <h1 className="mt-2 text-3xl font-bold text-stone-900">Dashboard</h1>
        </div>

        <span className="rounded-lg border border-stone-200 bg-white px-4 py-2 text-xs text-stone-600">
          {today}
        </span>
      </div>

      <section className="relative overflow-hidden rounded-3xl bg-[#39271e] p-8 text-white sm:p-10">
        <div className="relative z-10 max-w-xl">
          <p className="mb-4 text-xs font-semibold tracking-widest text-amber-300">
            {isAdmin ? "ADMIN WORKSPACE" : "WELCOME TO OUR CAFE"}
          </p>

          <h2 className="font-serif text-3xl leading-tight sm:text-4xl">
            Halo, {user?.nama || "Pelanggan"}!
          </h2>

          <p className="mt-4 text-sm leading-relaxed text-stone-300">
            {isAdmin
              ? "Kelola menu, data member, dan transaksi pemesanan Kafe Tekkom dalam satu dashboard."
              : "Temukan menu favoritmu dan nikmati pengalaman memesan yang lebih mudah bersama Kafe Tekkom."}
          </p>

          <Link
            to="/menu"
            className="mt-6 inline-block rounded-xl bg-[#d8b997] px-5 py-3 text-sm font-semibold text-[#39271e] transition hover:bg-amber-200"
          >
            {isAdmin ? "Kelola menu" : "Lihat menu"}
          </Link>
        </div>

        <div
          aria-hidden="true"
          className="absolute -bottom-16 -right-10 text-[200px] opacity-10"
        >
          ☕
        </div>
      </section>

      <section>
        <h2 className="mb-4 text-lg font-semibold text-stone-800">
          Ringkasan aktivitas
        </h2>

        {error && !loading && (
          <div className="mb-4 rounded-lg border border-amber-200 bg-amber-50 p-3 text-sm text-amber-800">
            Sebagian statistik belum dapat dimuat dari server.
          </div>
        )}

        <div
          className={`grid gap-5 ${
            isAdmin ? "sm:grid-cols-2 lg:grid-cols-3" : "sm:grid-cols-2"
          }`}
        >
          <StatCard
            label="Total Menu"
            value={displayValue(stats.menu)}
            description="Pilihan menu yang tersedia"
            symbol="☕"
            to="/menu"
          />

          {isAdmin && (
            <StatCard
              label="Total Member"
              value={displayValue(stats.member)}
              description="Jumlah member terdaftar"
              symbol="👥"
              to="/member"
            />
          )}

          <StatCard
            label={isAdmin ? "Total Pesanan" : "Pesanan Saya"}
            value={displayValue(stats.pesanan)}
            description={
              isAdmin
                ? "Seluruh transaksi pemesanan"
                : "Riwayat pesanan milikmu"
            }
            symbol="🧾"
            to="/pesanan"
          />
        </div>
      </section>

      <section>
        <h2 className="mb-4 text-lg font-semibold text-stone-800">
          Akses cepat
        </h2>

        <div className="grid gap-4 sm:grid-cols-2">
          <QuickLink
            title={isAdmin ? "Kelola Menu" : "Jelajahi Menu"}
            description="Lihat pilihan makanan dan minuman."
            symbol="☕"
            to="/menu"
          />

          {isAdmin && (
            <QuickLink
              title="Kelola Member"
              description="Kelola data member dan diskon."
              symbol="👥"
              to="/member"
            />
          )}

          <QuickLink
            title={isAdmin ? "Kelola Pesanan" : "Pesanan Saya"}
            description="Lihat dan pantau transaksi pemesanan."
            symbol="🧾"
            to="/pesanan"
          />

          <QuickLink
            title="Profil Saya"
            description="Lihat informasi akun dan hak akses."
            symbol="👤"
            to="/profil"
          />
        </div>
      </section>

      <footer className="border-t border-stone-200 pt-5 text-center text-xs text-stone-400">
        Kafe Tekkom — Sistem Pemesanan Kafe
        <br />
        Universitas Jenderal Soedirman
      </footer>
    </div>
  );
}

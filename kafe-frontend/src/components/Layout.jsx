import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

export default function Layout() {
  const { user, logout } = useAuth();

  const navItems = [
    { to: "/", label: "Dashboard", end: true },
    { to: "/menu", label: "Menu" },
    ...(user?.role === "admin" ? [{ to: "/member", label: "Member" }] : []),
    { to: "/pesanan", label: "Pesanan" },
    { to: "/profil", label: "Profil" },
  ];

  return (
    <div className="min-h-screen flex flex-col bg-gray-50">
      {/* Navbar */}
      <header className="bg-amber-800 text-white shadow">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-3">
          <span className="text-lg font-bold tracking-wide">
            Sistem Pemesanan Kafe
          </span>
          <div className="flex items-center gap-4 text-sm">
            <span>
              {user?.nama}{" "}
              <span className="rounded bg-amber-900 px-2 py-0.5 text-xs uppercase">
                {user?.role}
              </span>
            </span>
            <button
              type="button"
              onClick={logout}
              className="rounded bg-red-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-red-700"
            >
              Logout
            </button>
          </div>
        </div>
      </header>

      {/* Body: Sidebar + Main Content */}
      <div className="mx-auto flex w-full max-w-7xl flex-1 flex-col md:flex-row">
        <aside className="w-full border-b border-gray-200 bg-white md:w-56 md:border-b-0 md:border-r">
          <nav className="flex flex-row gap-1 overflow-x-auto p-3 md:flex-col">
            {navItems.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  `rounded-md px-3 py-2 text-sm font-medium transition ${
                    isActive
                      ? "bg-amber-100 text-amber-900"
                      : "text-gray-700 hover:bg-gray-100"
                  }`
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
        </aside>

        <main className="flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
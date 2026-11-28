import { Navigate, Route, Routes } from "react-router-dom";
import Layout from "./components/Layout";
import ProtectedRoute from "./components/ProtectedRoute";
import Dashboard from "./pages/Dashboard";
import Login from "./pages/Login";
import Member from "./pages/Member";
import Menu from "./pages/Menu";
import Pesanan from "./pages/Pesanan";
import Profil from "./pages/Profil";
import Register from "./pages/Register";

export default function App() {
  return (
    <Routes>
      {/* Route Publik */}
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />

      {/* Route Terlindungi di dalam Layout */}
      <Route
        element={
          <ProtectedRoute>
            <Layout />
          </ProtectedRoute>
        }
      >
        <Route path="/" element={<Dashboard />} />
        <Route path="/profil" element={<Profil />} />
        <Route path="/menu" element={<Menu />} />
        <Route path="/pesanan" element={<Pesanan />} />
        <Route
          path="/member"
          element={
            <ProtectedRoute adminOnly>
              <Member />
            </ProtectedRoute>
          }
        />
      </Route>

      {/* Fallback */}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
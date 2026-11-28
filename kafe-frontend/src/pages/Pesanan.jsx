import { useEffect, useState } from "react";
import { api } from "../api/client";
import Alert from "../components/Alert";
import DataTable from "../components/DataTable";
import FormField from "../components/FormField";
import Loading from "../components/Loading";
import { useAuth } from "../context/AuthContext";
import { formatRupiah, formatTanggal } from "../utils/format";

const PAGE_SIZE = 10;
const ORDER_STATUSES = ["menunggu", "diproses", "selesai"];
const inputClass =
  "w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 outline-none transition focus:border-amber-600 focus:ring-2 focus:ring-amber-100";

export default function Pesanan() {
  const { user } = useAuth();
  const isAdmin = user?.role === "admin";
  const [orders, setOrders] = useState([]);
  const [page, setPage] = useState(1);
  const [statusFilter, setStatusFilter] = useState("");
  const [totalOrders, setTotalOrders] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);
  const [notice, setNotice] = useState({ type: "", message: "" });
  const [rowActionId, setRowActionId] = useState(null);

  const [formOpen, setFormOpen] = useState(false);
  const [menus, setMenus] = useState([]);
  const [members, setMembers] = useState([]);
  const [menuLoading, setMenuLoading] = useState(false);
  const [memberLoading, setMemberLoading] = useState(false);
  const [menuError, setMenuError] = useState("");
  const [memberError, setMemberError] = useState("");
  const [items, setItems] = useState([{ menuId: "", jumlah: 1 }]);
  const [memberId, setMemberId] = useState("");
  const [formErrors, setFormErrors] = useState({});
  const [formError, setFormError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    let active = true;

    async function loadOrders() {
      setLoading(true);
      setLoadError("");

      const params = new URLSearchParams({
        page: String(page),
        limit: String(PAGE_SIZE),
      });
      if (statusFilter) params.set("status", statusFilter);

      try {
        const res = await api.get(`/pesanan?${params.toString()}`);
        if (!active) return;
        if (!res.ok || !res.body?.sukses) {
          setOrders([]);
          setTotalOrders(0);
          setLoadError(res.body?.pesan || "Gagal memuat pesanan.");
          return;
        }
        if (!Array.isArray(res.body.data) || !res.body.meta) {
          setOrders([]);
          setTotalOrders(0);
          setLoadError("Format respons pesanan tidak valid.");
          return;
        }

        setOrders(res.body.data);
        setTotalOrders(Number(res.body.meta.total) || 0);
      } catch (error) {
        if (active) {
          setOrders([]);
          setTotalOrders(0);
          setLoadError(error.message || "Gagal memuat pesanan.");
        }
      } finally {
        if (active) setLoading(false);
      }
    }

    loadOrders();
    return () => {
      active = false;
    };
  }, [page, statusFilter, reloadKey]);

  useEffect(() => {
    if (!formOpen) return undefined;

    let active = true;
    async function loadMenus() {
      setMenuLoading(true);
      setMenuError("");
      try {
        const res = await api.get("/menu?page=1&limit=100");
        if (!active) return;
        if (!res.ok || !res.body?.sukses || !Array.isArray(res.body.data)) {
          setMenus([]);
          setMenuError(res.body?.pesan || "Daftar menu tidak dapat dimuat.");
          return;
        }
        setMenus(res.body.data);
      } catch (error) {
        if (active) {
          setMenus([]);
          setMenuError(error.message || "Daftar menu tidak dapat dimuat.");
        }
      } finally {
        if (active) setMenuLoading(false);
      }
    }

    loadMenus();
    return () => {
      active = false;
    };
  }, [formOpen]);

  useEffect(() => {
    if (!formOpen || !isAdmin) {
      setMembers([]);
      setMemberId("");
      setMemberError("");
      return undefined;
    }

    let active = true;
    async function loadMembers() {
      setMemberLoading(true);
      setMemberError("");
      try {
        const res = await api.get("/member?page=1&limit=100&aktif=true");
        if (!active) return;
        if (!res.ok || !res.body?.sukses || !Array.isArray(res.body.data)) {
          setMembers([]);
          setMemberError(res.body?.pesan || "Daftar member tidak dapat dimuat.");
          return;
        }
        setMembers(res.body.data.filter((member) => member.aktif));
      } catch (error) {
        if (active) {
          setMembers([]);
          setMemberError(error.message || "Daftar member tidak dapat dimuat.");
        }
      } finally {
        if (active) setMemberLoading(false);
      }
    }

    loadMembers();
    return () => {
      active = false;
    };
  }, [formOpen, isAdmin]);

  const selectedMember = members.find(
    (member) => String(member.id) === memberId,
  );
  const diskonPersen = isAdmin && selectedMember
    ? Math.min(100, Math.max(0, Number(selectedMember.diskon) || 0))
    : 0;
  const subtotalPreview = items.reduce((sum, item) => {
    const menu = menus.find((entry) => String(entry.id) === item.menuId);
    const quantity = Number(item.jumlah);
    if (!menu || !Number.isFinite(quantity) || quantity <= 0) return sum;
    return sum + Number(menu.harga) * quantity;
  }, 0);
  const totalPreview =
    subtotalPreview - (subtotalPreview * diskonPersen) / 100;

  function openForm() {
    setItems([{ menuId: "", jumlah: 1 }]);
    setMemberId("");
    setFormErrors({});
    setFormError("");
    setMenuError("");
    setMemberError("");
    setFormOpen(true);
  }

  function closeForm() {
    if (submitting) return;
    setFormOpen(false);
  }

  function updateItem(index, field, value) {
    setItems((current) =>
      current.map((item, itemIndex) =>
        itemIndex === index ? { ...item, [field]: value } : item,
      ),
    );
    setFormErrors((current) => ({ ...current, items: "" }));
  }

  function addItem() {
    setItems((current) => [...current, { menuId: "", jumlah: 1 }]);
  }

  function removeItem(index) {
    setItems((current) => current.filter((_, itemIndex) => itemIndex !== index));
  }

  async function createOrder(event) {
    event.preventDefault();
    setFormError("");
    setFormErrors({});

    const errors = {};
    if (items.length === 0) errors.items = "Tambahkan minimal satu item.";
    items.forEach((item, index) => {
      if (!item.menuId) errors[`menu_${index}`] = "Pilih menu.";
      if (!Number.isInteger(Number(item.jumlah)) || Number(item.jumlah) < 1) {
        errors[`jumlah_${index}`] = "Jumlah minimal 1.";
      }
    });
    if (Object.keys(errors).length > 0) {
      setFormErrors(errors);
      return;
    }

    const request = {
      items: items.map((item) => ({
        menu_id: Number(item.menuId),
        jumlah: Number(item.jumlah),
      })),
    };
    if (isAdmin && memberId) request.member_id = Number(memberId);

    setSubmitting(true);
    try {
      const res = await api.post("/pesanan", request);
      if (!res.ok || !res.body?.sukses) {
        if (res.status === 422 && res.body?.errors) {
          setFormErrors(res.body.errors);
        } else {
          setFormError(res.body?.pesan || "Pesanan gagal dibuat.");
        }
        return;
      }

      setFormOpen(false);
      setNotice({ type: "success", message: res.body.pesan || "Pesanan dibuat." });
      setPage(1);
      setReloadKey((current) => current + 1);
    } catch (error) {
      setFormError(error.message || "Pesanan gagal dibuat.");
    } finally {
      setSubmitting(false);
    }
  }

  async function updateOrderStatus(order, status) {
    if (!isAdmin || status === order.status) return;

    setRowActionId(order.id);
    setNotice({ type: "", message: "" });
    try {
      const res = await api.put(`/pesanan/${order.id}`, { status });
      if (!res.ok || !res.body?.sukses) {
        setNotice({
          type: "error",
          message: res.body?.pesan || "Status pesanan gagal diperbarui.",
        });
        return;
      }
      setNotice({ type: "success", message: res.body.pesan || "Status diperbarui." });
      setReloadKey((current) => current + 1);
    } catch (error) {
      setNotice({
        type: "error",
        message: error.message || "Status pesanan gagal diperbarui.",
      });
    } finally {
      setRowActionId(null);
    }
  }

  async function deleteOrder(order) {
    if (!isAdmin || !window.confirm(`Hapus pesanan #${order.id}?`)) return;

    setRowActionId(order.id);
    setNotice({ type: "", message: "" });
    try {
      const res = await api.delete(`/pesanan/${order.id}`);
      if (!res.ok || !res.body?.sukses) {
        setNotice({
          type: "error",
          message: res.body?.pesan || "Pesanan gagal dihapus.",
        });
        return;
      }

      setNotice({ type: "success", message: res.body.pesan || "Pesanan dihapus." });
      if (orders.length === 1 && page > 1) {
        setPage((current) => current - 1);
      } else {
        setReloadKey((current) => current + 1);
      }
    } catch (error) {
      setNotice({
        type: "error",
        message: error.message || "Pesanan gagal dihapus.",
      });
    } finally {
      setRowActionId(null);
    }
  }

  const columns = [
    {
      key: "id",
      label: "ID",
      render: (order) => <span className="font-semibold">#{order.id}</span>,
    },
    {
      key: "member",
      label: "Member",
      render: (order) => order.member?.nama || "Tanpa member",
    },
    {
      key: "detail",
      label: "Detail menu",
      render: (order) =>
        order.detail?.length ? (
          <ul className="min-w-40 space-y-1">
            {order.detail.map((detail, index) => (
              <li key={`${detail.menu?.id || "menu"}-${index}`}>
                <span className="font-medium">{detail.menu?.nama || "Menu"}</span>
                <span className="text-gray-500"> × {detail.jumlah}</span>
                <span className="block text-xs text-gray-500">
                  {formatRupiah(detail.subtotal_item)}
                </span>
              </li>
            ))}
          </ul>
        ) : (
          "-"
        ),
    },
    {
      key: "subtotal",
      label: "Subtotal",
      render: (order) => formatRupiah(order.subtotal),
    },
    {
      key: "diskon",
      label: "Diskon",
      render: (order) => `${order.diskon_persen}%`,
    },
    {
      key: "total",
      label: "Total",
      render: (order) => <span className="font-semibold">{formatRupiah(order.total)}</span>,
    },
    {
      key: "status",
      label: "Status",
      render: (order) => {
        const statusClass = {
          menunggu: "bg-yellow-100 text-yellow-800",
          diproses: "bg-blue-100 text-blue-800",
          selesai: "bg-green-100 text-green-800",
        }[order.status] || "bg-gray-100 text-gray-700";
        return (
          <div>
            <span className={`rounded-full px-2.5 py-1 text-xs font-medium ${statusClass}`}>
              {order.status}
            </span>
            <span className="mt-1 block whitespace-nowrap text-xs text-gray-500">
              {formatTanggal(order.created_at)}
            </span>
          </div>
        );
      },
    },
  ];

  if (isAdmin) {
    columns.push({
      key: "aksi",
      label: "Aksi",
      render: (order) => (
        <div className="flex min-w-48 flex-col gap-2">
          <select
            aria-label={`Status pesanan ${order.id}`}
            className={inputClass}
            value={order.status}
            disabled={rowActionId === order.id}
            onChange={(event) => updateOrderStatus(order, event.target.value)}
          >
            {ORDER_STATUSES.map((status) => (
              <option key={status} value={status}>
                {status}
              </option>
            ))}
          </select>
          <button
            type="button"
            disabled={rowActionId === order.id}
            onClick={() => deleteOrder(order)}
            className="rounded-md bg-red-600 px-3 py-2 text-xs font-medium text-white hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {rowActionId === order.id ? "Memproses..." : "Hapus"}
          </button>
        </div>
      ),
    });
  }

  const totalPages = Math.max(1, Math.ceil(totalOrders / PAGE_SIZE));

  return (
    <section className="space-y-5">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Pesanan</h1>
          <p className="mt-1 text-sm text-gray-600">
            {isAdmin
              ? "Kelola pesanan, status, dan detail transaksi."
              : "Lihat riwayat dan buat pesanan baru."}
          </p>
        </div>
        <button
          type="button"
          onClick={openForm}
          className="rounded-md bg-amber-700 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-amber-800"
        >
          Buat pesanan
        </button>
      </div>

      {notice.message && (
        <Alert
          type={notice.type}
          message={notice.message}
          onClose={() => setNotice({ type: "", message: "" })}
        />
      )}
      {loadError && <Alert type="error" message={loadError} />}

      <div className="flex flex-col gap-3 rounded-lg border border-gray-200 bg-white p-4 shadow-sm sm:flex-row sm:items-end">
        <FormField label="Filter status">
          <select
            className={inputClass}
            value={statusFilter}
            onChange={(event) => {
              setStatusFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="">Semua status</option>
            {ORDER_STATUSES.map((status) => (
              <option key={status} value={status}>
                {status}
              </option>
            ))}
          </select>
        </FormField>
        <p className="pb-4 text-sm text-gray-500">
          {isAdmin ? "Semua pesanan" : "Pesanan akun Anda"} · {totalOrders} data
        </p>
      </div>

      {loading ? (
        <Loading text="Memuat pesanan..." />
      ) : (
        <DataTable
          columns={columns}
          data={orders}
          page={page}
          totalPages={totalPages}
          onPageChange={setPage}
          pageSize={PAGE_SIZE}
        />
      )}

      {formOpen && (
        <div className="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-black/50 p-4 sm:items-center">
          <div
            className="my-auto w-full max-w-3xl rounded-xl bg-white shadow-xl"
            role="dialog"
            aria-modal="true"
            aria-labelledby="pesanan-form-title"
          >
            <div className="flex items-start justify-between border-b border-gray-200 px-5 py-4">
              <div>
                <h2 id="pesanan-form-title" className="text-lg font-bold text-gray-900">
                  Buat pesanan
                </h2>
                <p className="mt-1 text-sm text-gray-500">
                  Harga akhir dan diskon akan dihitung ulang oleh server.
                </p>
              </div>
              <button
                type="button"
                onClick={closeForm}
                disabled={submitting}
                className="rounded-md px-2 py-1 text-xl leading-none text-gray-500 hover:bg-gray-100 disabled:opacity-50"
                aria-label="Tutup form pesanan"
              >
                ×
              </button>
            </div>

            <form onSubmit={createOrder} className="space-y-4 p-5">
              {formError && <Alert type="error" message={formError} />}
              {formErrors.items && <Alert type="error" message={formErrors.items} />}

              {menuLoading ? (
                <Loading text="Memuat menu..." />
              ) : menuError ? (
                <Alert type="error" message={menuError} />
              ) : menus.length === 0 ? (
                <Alert type="warning" message="Belum ada menu yang dapat dipesan." />
              ) : (
                <div className="space-y-3">
                  {items.map((item, index) => {
                    const selectedMenu = menus.find(
                      (menu) => String(menu.id) === item.menuId,
                    );
                    return (
                      <div
                        key={index}
                        className="grid gap-3 rounded-lg border border-gray-200 p-3 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_auto]"
                      >
                        <FormField
                          label={`Menu ${index + 1}`}
                          error={formErrors[`menu_${index}`] || formErrors.menu_id}
                        >
                          <select
                            className={inputClass}
                            value={item.menuId}
                            onChange={(event) =>
                              updateItem(index, "menuId", event.target.value)
                            }
                            required
                          >
                            <option value="">Pilih menu</option>
                            {menus.map((menu) => (
                              <option key={menu.id} value={menu.id}>
                                {menu.nama} — {formatRupiah(menu.harga)}
                              </option>
                            ))}
                          </select>
                        </FormField>
                        <FormField
                          label="Jumlah"
                          error={formErrors[`jumlah_${index}`] || formErrors.jumlah}
                        >
                          <input
                            className={inputClass}
                            type="number"
                            min="1"
                            step="1"
                            value={item.jumlah}
                            onChange={(event) =>
                              updateItem(index, "jumlah", event.target.value)
                            }
                            required
                          />
                          {selectedMenu && (
                            <p className="mt-1 text-xs text-gray-500">
                              {formatRupiah(selectedMenu.harga)} per item
                            </p>
                          )}
                        </FormField>
                        <div className="flex items-end pb-4">
                          <button
                            type="button"
                            disabled={items.length <= 1}
                            onClick={() => removeItem(index)}
                            className="rounded-md border border-red-200 px-3 py-2 text-sm font-medium text-red-700 hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-40"
                          >
                            Hapus item
                          </button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}

              {menuError && menuLoading === false && (
                <p className="text-xs text-gray-500">
                  Form tetap dapat dicoba kembali setelah layanan menu tersedia.
                </p>
              )}

              <button
                type="button"
                onClick={addItem}
                disabled={menuLoading || menus.length === 0}
                className="rounded-md border border-amber-700 px-3 py-2 text-sm font-medium text-amber-800 hover:bg-amber-50 disabled:cursor-not-allowed disabled:opacity-50"
              >
                Tambah item
              </button>

              {isAdmin && (
                <FormField label="Member (opsional)" error={formErrors.member_id}>
                  {memberLoading ? (
                    <p className="text-sm text-gray-500">Memuat member...</p>
                  ) : (
                    <select
                      className={inputClass}
                      value={memberId}
                      onChange={(event) => setMemberId(event.target.value)}
                    >
                      <option value="">Tanpa member</option>
                      {members.map((member) => (
                        <option key={member.id} value={member.id}>
                          {member.nama} — diskon {member.diskon}%
                        </option>
                      ))}
                    </select>
                  )}
                  {memberError && (
                    <p className="mt-1 text-xs text-red-600">{memberError}</p>
                  )}
                </FormField>
              )}

              <div className="rounded-lg bg-amber-50 p-4 text-sm">
                <div className="flex justify-between gap-4 text-gray-700">
                  <span>Subtotal preview</span>
                  <span>{formatRupiah(subtotalPreview)}</span>
                </div>
                <div className="mt-2 flex justify-between gap-4 text-gray-700">
                  <span>Diskon preview ({diskonPersen}%)</span>
                  <span>-{formatRupiah((subtotalPreview * diskonPersen) / 100)}</span>
                </div>
                <div className="mt-3 flex justify-between gap-4 border-t border-amber-200 pt-3 font-bold text-gray-900">
                  <span>Perkiraan total</span>
                  <span>{formatRupiah(totalPreview)}</span>
                </div>
              </div>

              <div className="flex flex-col-reverse justify-end gap-2 border-t border-gray-100 pt-4 sm:flex-row">
                <button
                  type="button"
                  onClick={closeForm}
                  disabled={submitting}
                  className="rounded-md border border-gray-300 px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50"
                >
                  Batal
                </button>
                <button
                  type="submit"
                  disabled={submitting || menuLoading || menus.length === 0}
                  className="rounded-md bg-amber-700 px-4 py-2 text-sm font-semibold text-white hover:bg-amber-800 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {submitting ? "Menyimpan..." : "Buat pesanan"}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </section>
  );
}
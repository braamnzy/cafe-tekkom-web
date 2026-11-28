import { useState } from "react";

export default function DataTable({
  columns = [],
  data = [],
  onEdit,
  onDelete,
  page,
  totalPages,
  onPageChange,
  pageSize = 10,
}) {
  const [internalPage, setInternalPage] = useState(1);

  const isServerPaginated =
    typeof page === "number" &&
    typeof totalPages === "number" &&
    typeof onPageChange === "function";

  const currentPage = isServerPaginated ? page : internalPage;
  const computedTotalPages = isServerPaginated
    ? Math.max(1, totalPages)
    : Math.max(1, Math.ceil(data.length / pageSize));

  const displayedData = isServerPaginated
    ? data
    : data.slice((currentPage - 1) * pageSize, currentPage * pageSize);

  const handlePageChange = (newPage) => {
    if (newPage < 1 || newPage > computedTotalPages) return;
    if (isServerPaginated) {
      onPageChange(newPage);
    } else {
      setInternalPage(newPage);
    }
  };

  const hasActions = Boolean(onEdit || onDelete);

  return (
    <div className="overflow-hidden rounded-lg border border-gray-200 bg-white shadow-sm">
      <div className="overflow-x-auto">
        <table className="min-w-full divide-y divide-gray-200 text-sm">
          <thead className="bg-gray-50">
            <tr>
              {columns.map((col, idx) => (
                <th
                  key={col.key || idx}
                  className="px-4 py-3 text-left font-semibold text-gray-700"
                >
                  {col.label}
                </th>
              ))}
              {hasActions && (
                <th className="px-4 py-3 text-right font-semibold text-gray-700">
                  Aksi
                </th>
              )}
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {displayedData.length === 0 ? (
              <tr>
                <td
                  colSpan={columns.length + (hasActions ? 1 : 0)}
                  className="px-4 py-8 text-center text-gray-500"
                >
                  Tidak ada data.
                </td>
              </tr>
            ) : (
              displayedData.map((row, rowIdx) => (
                <tr key={row.id || rowIdx} className="hover:bg-gray-50">
                  {columns.map((col, colIdx) => (
                    <td key={col.key || colIdx} className="px-4 py-3 text-gray-700">
                      {col.render ? col.render(row) : row[col.key]}
                    </td>
                  ))}
                  {hasActions && (
                    <td className="space-x-2 whitespace-nowrap px-4 py-3 text-right">
                      {onEdit && (
                        <button
                          type="button"
                          onClick={() => onEdit(row)}
                          className="rounded bg-amber-500 px-2.5 py-1 text-xs font-medium text-white hover:bg-amber-600"
                        >
                          Edit
                        </button>
                      )}
                      {onDelete && (
                        <button
                          type="button"
                          onClick={() => onDelete(row)}
                          className="rounded bg-red-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-red-700"
                        >
                          Hapus
                        </button>
                      )}
                    </td>
                  )}
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {computedTotalPages > 1 && (
        <div className="flex items-center justify-between border-t border-gray-200 bg-gray-50 px-4 py-3 text-xs text-gray-600">
          <span>
            Halaman {currentPage} dari {computedTotalPages}
          </span>
          <div className="space-x-2">
            <button
              type="button"
              disabled={currentPage <= 1}
              onClick={() => handlePageChange(currentPage - 1)}
              className="rounded border border-gray-300 bg-white px-3 py-1 font-medium hover:bg-gray-100 disabled:opacity-50"
            >
              Sebelumnya
            </button>
            <button
              type="button"
              disabled={currentPage >= computedTotalPages}
              onClick={() => handlePageChange(currentPage + 1)}
              className="rounded border border-gray-300 bg-white px-3 py-1 font-medium hover:bg-gray-100 disabled:opacity-50"
            >
              Berikutnya
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
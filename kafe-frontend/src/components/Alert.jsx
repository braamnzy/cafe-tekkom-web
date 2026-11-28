export default function Alert({ type = "info", message, onClose }) {
  if (!message) return null;

  const styles = {
    success: "bg-green-50 border-green-400 text-green-800",
    error: "bg-red-50 border-red-400 text-red-800",
    warning: "bg-yellow-50 border-yellow-400 text-yellow-800",
    info: "bg-blue-50 border-blue-400 text-blue-800",
  };

  return (
    <div
      className={`mb-4 flex items-center justify-between rounded-lg border px-4 py-3 text-sm ${
        styles[type] || styles.info
      }`}
      role="alert"
    >
      <span>{message}</span>
      {onClose && (
        <button
          type="button"
          onClick={onClose}
          className="ml-4 font-bold opacity-70 hover:opacity-100"
          aria-label="Tutup"
        >
          ×
        </button>
      )}
    </div>
  );
}
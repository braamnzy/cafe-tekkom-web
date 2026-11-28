export default function Loading({ text = "Memuat data..." }) {
  return (
    <div className="flex flex-col items-center justify-center py-12 text-gray-500">
      <div className="h-8 w-8 animate-spin rounded-full border-4 border-amber-600 border-t-transparent"></div>
      <p className="mt-3 text-sm font-medium">{text}</p>
    </div>
  );
}
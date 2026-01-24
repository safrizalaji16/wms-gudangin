// src/components/Table.jsx
export default function Table({ columns, data }) {
    return (
        <table className="w-full border border-gray-300 rounded-lg text-sm">
            <thead className="bg-gray-100">
                <tr>
                    {columns.map(col => (
                        <th key={col} className="p-2 border-b border-gray-300">{col}</th>
                    ))}
                </tr>
            </thead>
            <tbody>
                {data.length === 0 && (
                    <tr>
                        <td colSpan={columns.length} className="text-center p-3 text-gray-500">
                            No data available
                        </td>
                    </tr>
                )}
                {data.map((row, i) => (
                    <tr key={i} className="hover:bg-gray-50">
                        {Object.values(row).map((val, j) => (
                            <td key={j} className="p-2 border-b border-gray-200">{val}</td>
                        ))}
                    </tr>
                ))}
            </tbody>
        </table>
    );
}

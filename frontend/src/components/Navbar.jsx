import { Link } from "react-router-dom";

export default function Navbar() {
    return (
        <div className="w-full bg-white border-b shadow-sm">
            <div className="max-w-6xl mx-auto px-6 py-3 flex justify-between items-center">
                <div className="text-xl font-semibold text-indigo-600">SAMB System</div>

                <div className="flex space-x-6 text-gray-700">
                    <Link to="/" className="hover:text-indigo-600 transition">Dashboard</Link>
                    <Link to="/inbound" className="hover:text-indigo-600 transition">Inbound</Link>
                    <Link to="/outbound" className="hover:text-indigo-600 transition">Outbound</Link>
                </div>
            </div>
        </div>
    );
}

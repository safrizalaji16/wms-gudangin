import { Link, useLocation } from "react-router-dom";

export default function Navbar() {
    const location = useLocation();

    const menu = [
        { label: "Dashboard", to: "/" },
        { label: "Inbound", to: "/inbound" },
        { label: "Outbound", to: "/outbound" },
    ];

    return (
        <nav className="bg-primary text-white px-6 py-4 shadow-md">
            <div className="max-w-7xl mx-auto flex justify-between items-center">

                <div className="text-xl font-semibold tracking-wide">
                    SAMB System
                </div>

                <div className="flex items-center space-x-6">
                    {menu.map((m) => (
                        <Link
                            key={m.to}
                            to={m.to}
                            className={`hover:text-gray-200 transition ${location.pathname.startsWith(m.to) ? "font-semibold underline" : ""
                                }`}
                        >
                            {m.label}
                        </Link>
                    ))}
                </div>

            </div>
        </nav>
    );
}

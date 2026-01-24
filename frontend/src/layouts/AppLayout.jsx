import { Outlet } from "react-router-dom";
import Navbar from "../components/Navbar";
import { useState } from "react";
import LoadingOverlay from "../components/LoadingOverlay";

export default function AppLayout() {
    const [loading, setLoading] = useState(false);

    return (
        <div className="min-h-screen bg-soft">

            <LoadingOverlay loading={loading} />

            <Navbar />

            <div className="max-w-7xl mx-auto px-6 py-6">
                <Outlet context={{ setLoading }} />
            </div>

        </div>
    );
}

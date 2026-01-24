import { Routes, Route, Navigate } from "react-router-dom";
import AppLayout from "./layouts/AppLayout";

import Dashboard from "./pages/Dashboard";
import InboundList from "./pages/InboundList";
import InboundCreate from "./pages/InboundCreate";

import OutboundList from "./pages/OutboundList";
import OutboundCreate from "./pages/OutboundCreate";

export default function App() {
    return (
        <Routes>

            <Route element={<AppLayout />}>

                <Route path="/" element={<Dashboard />} />

                <Route path="/inbound" element={<InboundList />} />
                <Route path="/inbound/create" element={<InboundCreate />} />

                <Route path="/outbound" element={<OutboundList />} />
                <Route path="/outbound/create" element={<OutboundCreate />} />

                <Route path="*" element={<Navigate to="/" replace />} />

            </Route>

        </Routes>
    );
}

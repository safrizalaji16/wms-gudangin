import { Routes, Route, Navigate } from "react-router-dom";
import AppLayout from "./layouts/AppLayout";
import ProtectedRoute from "./components/ProtectedRoute";
import { isAuthenticated } from "./libs/auth";

import Login from "./pages/Login";
import Dashboard from "./pages/Dashboard";
import InboundList from "./pages/InboundList";
import InboundCreate from "./pages/InboundCreate";
import OutboundList from "./pages/OutboundList";
import OutboundCreate from "./pages/OutboundCreate";
import TransactionDetail, { transactionPages } from "./pages/TransactionDetail";
import MasterDataPage from "./pages/MasterDataPage";
import HistoryPage from "./pages/HistoryPage";
import { historyPages, masterPages } from "./pages/pageConfigs";
import StockMutationsPage from "./pages/StockMutationsPage";
import StockByProductPage from "./pages/StockByProductPage";

export default function App() {
    return (
        <Routes>

            <Route
                path="/login"
                element={isAuthenticated() ? <Navigate to="/" replace /> : <Login />}
            />

            <Route
                element={
                    <ProtectedRoute>
                        <AppLayout />
                    </ProtectedRoute>
                }
            >
                <Route path="/" element={<Dashboard />} />

                <Route path="/inbound" element={<InboundList />} />
                <Route path="/inbound/create" element={<InboundCreate />} />
                <Route path="/inbound/:id" element={<TransactionDetail config={transactionPages.inbound} />} />

                <Route path="/outbound" element={<OutboundList />} />
                <Route path="/outbound/create" element={<OutboundCreate />} />
                <Route path="/outbound/:id" element={<TransactionDetail config={transactionPages.outbound} />} />

                <Route path="/products" element={<MasterDataPage config={masterPages.products} />} />
                <Route path="/suppliers" element={<MasterDataPage config={masterPages.suppliers} />} />
                <Route path="/customers" element={<MasterDataPage config={masterPages.customers} />} />
                <Route path="/warehouses" element={<MasterDataPage config={masterPages.warehouses} />} />

                <Route path="/stock-adjustments" element={<HistoryPage config={historyPages.stockAdjustments} />} />
                <Route path="/stock-opnames" element={<HistoryPage config={historyPages.stockOpnames} />} />
                <Route path="/stock/mutations" element={<StockMutationsPage />} />
                <Route path="/stock/products" element={<StockByProductPage />} />

                <Route path="*" element={<Navigate to="/" replace />} />
            </Route>

        </Routes>
    );
}

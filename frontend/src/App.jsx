import { Navigate, Route, Routes } from "react-router-dom";
import GuestRoute from "./components/GuestRoute";
import ProtectedRoute from "./components/ProtectedRoute";
import RoleRoute from "./components/RoleRoute";
import AppLayout from "./layouts/AppLayout";
import AccountPage from "./pages/AccountPage";
import AuditLogPage from "./pages/AuditLogPage";
import Dashboard from "./pages/Dashboard";
import Login from "./pages/Login";
import MasterDataPage from "./pages/MasterDataPage";
import { masterPages } from "./pages/pageConfigs";
import StockByProductPage from "./pages/StockByProductPage";
import StockMutationsPage from "./pages/StockMutationsPage";
import StockReportPage from "./pages/StockReportPage";
import TransactionCreate from "./pages/TransactionCreate";
import TransactionDetail from "./pages/TransactionDetail";
import TransactionList from "./pages/TransactionList";
import { transactionPages } from "./pages/transactionPageConfigs";
import UsersPage from "./pages/UsersPage";
import { canManageUsers } from "./utils/roles";

const ownerOnly = (page) => <RoleRoute allowed={canManageUsers}>{page}</RoleRoute>;

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<GuestRoute><Login /></GuestRoute>} />

      <Route element={<ProtectedRoute><AppLayout /></ProtectedRoute>}>
        <Route path="/" element={<Dashboard />} />

        {Object.entries(transactionPages).map(([key, config]) => (
          <Route key={key} path={config.path}>
            <Route index element={<TransactionList config={config} />} />
            <Route path="create" element={<TransactionCreate config={config} />} />
            <Route path=":id" element={<TransactionDetail config={config} />} />
          </Route>
        ))}

        {Object.entries(masterPages).map(([path, config]) => (
          <Route key={path} path={`/${path}`} element={<MasterDataPage config={config} />} />
        ))}

        <Route path="/stock" element={<StockReportPage />} />
        <Route path="/stock/products" element={<StockByProductPage />} />
        <Route path="/stock/mutations" element={<StockMutationsPage />} />

        <Route path="/account" element={<AccountPage />} />
        <Route path="/users" element={ownerOnly(<UsersPage />)} />
        <Route path="/audit-logs" element={ownerOnly(<AuditLogPage />)} />

        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}

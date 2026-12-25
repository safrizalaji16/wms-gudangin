import { Navigate, useLocation } from "react-router-dom";
import { isAuthenticated } from "../libs/auth";

export default function ProtectedRoute({ children }) {
  const location = useLocation();
  if (!isAuthenticated()) {
    return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}` }} />;
  }
  return children;
}

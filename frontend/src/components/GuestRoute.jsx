import { Navigate } from "react-router-dom";
import { isAuthenticated } from "../libs/auth";

// Checks the session on every render. App renders only once, so a check in its
// route table would still see the old session after a logout.
export default function GuestRoute({ children }) {
  return isAuthenticated() ? <Navigate to="/" replace /> : children;
}

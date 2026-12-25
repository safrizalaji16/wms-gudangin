import { getUser } from "../libs/auth";

const MANAGERS = ["OWNER", "ADMIN"];

const hasRole = (roles) => roles.includes(getUser()?.roleCode);

// These only decide what the interface shows. The API enforces the same rules.
export const canManageMasterData = () => hasRole(MANAGERS);
export const canCancelTransactions = () => hasRole(MANAGERS);
export const canExportReports = () => hasRole(MANAGERS);
export const canManageUsers = () => hasRole(["OWNER"]);

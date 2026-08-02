import { getUser } from "../libs/auth";

export function canManageMasterData() {
  const role = getUser()?.roleCode;
  return role === "OWNER" || role === "ADMIN";
}

export function canManageInventoryTransactions() {
  const role = getUser()?.roleCode;
  return role === "OWNER" || role === "ADMIN" || role === "WAREHOUSE_STAFF";
}

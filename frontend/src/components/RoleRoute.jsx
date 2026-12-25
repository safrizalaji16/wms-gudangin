import ErrorState from "./ErrorState";

// `allowed` is one of the checks in utils/roles.
export default function RoleRoute({ allowed, children }) {
  if (!allowed()) {
    return <ErrorState title="Akses dibatasi" message="Role Anda tidak memiliki akses ke halaman ini." />;
  }
  return children;
}

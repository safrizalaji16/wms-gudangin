import { Component } from "react";
import ErrorState from "./ErrorState";

// Keeps a crash in one page from blanking the whole application.
export default class ErrorBoundary extends Component {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <ErrorState
        title="Halaman ini gagal ditampilkan"
        message="Muat ulang halaman. Jika masih terjadi, hubungi admin."
        onRetry={() => window.location.reload()}
      />
    );
  }
}

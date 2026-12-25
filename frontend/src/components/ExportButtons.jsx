import { useState } from "react";
import { FileSpreadsheet, FileText } from "lucide-react";
import { alertError } from "../libs/alert";
import { extractApiError } from "../utils/errors";
import { canExportReports } from "../utils/roles";
import Button from "./Button";

const FORMATS = [
  { format: "xlsx", label: "Excel", icon: FileSpreadsheet },
  { format: "pdf", label: "PDF", icon: FileText },
];

export default function ExportButtons({ download, filters }) {
  const [exporting, setExporting] = useState("");

  if (!canExportReports()) return null;

  async function handleExport(format) {
    setExporting(format);
    try {
      await download(format, filters);
    } catch (error) {
      await alertError(extractApiError(error));
    } finally {
      setExporting("");
    }
  }

  return FORMATS.map(({ format, label, icon }) => (
    <Button key={format} variant="outline" icon={icon} loading={exporting === format} disabled={!!exporting} onClick={() => handleExport(format)}>
      Unduh {label}
    </Button>
  ));
}

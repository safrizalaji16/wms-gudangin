import { RotateCcw } from "lucide-react";
import Button from "./Button";
import Card from "./Card";

export default function FilterBar({ children, onReset, canReset }) {
  return (
    <Card>
      <div className="filter-grid">
        {children}
        <div className="flex items-end">
          <Button variant="outline" icon={RotateCcw} className="w-full" disabled={!canReset} onClick={onReset}>Reset</Button>
        </div>
      </div>
    </Card>
  );
}

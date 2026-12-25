import { useState } from "react";
import { axisTicks } from "../utils/chart";
import { formatDate, formatNumber } from "../utils/format";
import Button from "./Button";
import Card from "./Card";
import DataTable from "./DataTable";

const SERIES = [
  { key: "inPcs", label: "Masuk", className: "series-in" },
  { key: "outPcs", label: "Keluar", className: "series-out" },
];

const shortDate = new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short" });
const compactNumber = new Intl.NumberFormat("id-ID", { notation: "compact", maximumFractionDigits: 1 });

function formatTick(value, max) {
  return max >= 10000 ? compactNumber.format(value) : formatNumber(value);
}

const columns = [
  { key: "date", header: "Tanggal", render: (row) => formatDate(row.date) },
  ...SERIES.map(({ key, label }) => ({ key, header: `${label} (Pcs)`, align: "right", render: (row) => formatNumber(row[key]) })),
];

function DayColumn({ day, max, position, active, onActivate, onLeave }) {
  const summary = SERIES.map(({ key, label }) => `${label.toLowerCase()} ${formatNumber(day[key])} pcs`).join(", ");

  return (
    <div
      className={`chart-day ${active ? "active" : ""}`}
      tabIndex={0}
      role="img"
      aria-label={`${formatDate(day.date)}: ${summary}`}
      onPointerEnter={onActivate}
      onPointerLeave={onLeave}
      onFocus={onActivate}
      onBlur={onLeave}
    >
      <div className="chart-bars">
        {SERIES.map(({ key, className }) => (
          <div key={key} className={`chart-bar ${className}`} style={{ height: `${(day[key] / max) * 100}%` }} />
        ))}
      </div>
      {active ? (
        <div className={`chart-tooltip ${position > 0.6 ? "to-left" : ""}`}>
          <div className="text-xs text-muted">{formatDate(day.date)}</div>
          {SERIES.map(({ key, label, className }) => (
            <div key={key} className="mt-1 flex items-center gap-2 whitespace-nowrap">
              <span className={`chart-line-key ${className}`} />
              <strong>{formatNumber(day[key])}</strong>
              <span className="text-muted">{label}</span>
            </div>
          ))}
        </div>
      ) : null}
      <div className="chart-date">{shortDate.format(new Date(`${day.date}T00:00:00`))}</div>
    </div>
  );
}

function Plot({ days }) {
  const [activeDate, setActiveDate] = useState("");
  const ticks = axisTicks(Math.max(...days.flatMap((day) => [day.inPcs, day.outPcs])));
  const max = ticks.at(-1);

  return (
    <div className="chart">
      <div className="chart-axis" aria-hidden="true">
        {ticks.map((tick) => (
          <div key={tick} className="chart-tick" style={{ bottom: `${(tick / max) * 100}%` }}>{formatTick(tick, max)}</div>
        ))}
      </div>
      <div className="chart-plot">
        {ticks.map((tick) => <div key={tick} className="chart-gridline" style={{ bottom: `${(tick / max) * 100}%` }} />)}
        <div className="chart-days">
          {days.map((day, index) => (
            <DayColumn
              key={day.date}
              day={day}
              max={max}
              position={index / days.length}
              active={activeDate === day.date}
              onActivate={() => setActiveDate(day.date)}
              onLeave={() => setActiveDate("")}
            />
          ))}
        </div>
      </div>
    </div>
  );
}

export default function MovementChart({ days }) {
  const [asTable, setAsTable] = useState(false);
  const hasMovement = days.some((day) => day.inPcs > 0 || day.outPcs > 0);

  return (
    <Card
      title={`Pergerakan stok ${days.length} hari terakhir`}
      subtitle="Jumlah pcs masuk dan keluar per hari, termasuk koreksi dan pembatalan."
      actions={hasMovement ? (
        <Button variant="outline" size="sm" onClick={() => setAsTable(!asTable)}>{asTable ? "Lihat grafik" : "Lihat tabel"}</Button>
      ) : null}
    >
      {asTable || !hasMovement ? (
        <DataTable columns={columns} rows={hasMovement ? days : []} rowKey="date" emptyMessage="Belum ada pergerakan stok." />
      ) : (
        <>
          <div className="mb-3 flex gap-4 text-sm text-muted">
            {SERIES.map(({ key, label, className }) => (
              <span key={key} className="flex items-center gap-2"><span className={`chart-swatch ${className}`} />{label}</span>
            ))}
          </div>
          <Plot days={days} />
        </>
      )}
    </Card>
  );
}

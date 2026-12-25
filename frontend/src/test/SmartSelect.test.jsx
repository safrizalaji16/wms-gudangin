import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import SmartSelect from "../components/SmartSelect";

const items = [
  { id: "a", name: "Beras 5 kg", sku: "899" },
  { id: "b", name: "Beras 10 kg", sku: "8991" },
  { id: "c", name: "Gula", sku: "700" },
];

function Controlled({ initial = "", onChange }) {
  const [value, setValue] = useState(initial);
  return (
    <SmartSelect
      label="Produk"
      items={items}
      labelKey="name"
      codeKey="sku"
      valueKey="id"
      value={value}
      onChange={(next) => {
        setValue(next);
        onChange(next);
      }}
    />
  );
}

function setup(initial) {
  const onChange = vi.fn();
  render(<Controlled initial={initial} onChange={onChange} />);
  return { onChange, input: screen.getByRole("combobox", { name: "Produk" }) };
}

describe("SmartSelect", () => {
  it("clears the selection as soon as its text is edited", async () => {
    const { onChange, input } = setup("a");
    expect(input).toHaveValue("Beras 5 kg");
    await userEvent.type(input, "x");
    expect(onChange).toHaveBeenLastCalledWith("");
  });

  it("filters by name and picks an option with the mouse", async () => {
    const { onChange, input } = setup();
    await userEvent.type(input, "beras");
    expect(screen.getAllByRole("option")).toHaveLength(2);
    await userEvent.click(screen.getByRole("option", { name: /10 kg/ }));
    expect(onChange).toHaveBeenLastCalledWith("b");
    expect(input).toHaveValue("Beras 10 kg");
    expect(screen.queryByRole("option")).not.toBeInTheDocument();
  });

  it("picks an option with the keyboard", async () => {
    const { onChange, input } = setup();
    await userEvent.type(input, "{ArrowDown}{ArrowDown}{Enter}");
    expect(onChange).toHaveBeenLastCalledWith("c");
  });

  it("prefers an exact code over a longer code that starts the same", async () => {
    const { onChange, input } = setup();
    await userEvent.type(input, "899{Enter}");
    expect(onChange).toHaveBeenLastCalledWith("a");
  });

  it("drops text that was never matched to an item", async () => {
    const { input } = setup();
    await userEvent.type(input, "tidak ada");
    expect(screen.getByText("Tidak ada yang cocok.")).toBeInTheDocument();
    await userEvent.tab();
    expect(input).toHaveValue("");
  });
});

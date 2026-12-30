"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { IndianRupee, Pencil, Send } from "lucide-react";
import { useMemo, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { CollapsibleSection } from "@/components/collapsible-section";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { MilkCustomer, MilkSale } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";

const inputClass = "form-control";
const farmTimeZone = "Asia/Kolkata";

const customerKinds = ["HOUSEHOLD", "DAIRY", "COLLECTION_CENTRE", "OTHER"] as const;
const paymentMethods = ["CASH", "UPI", "BANK"] as const;

function farmToday(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: farmTimeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
}

function parseTotal(litres: string, rate: string): string {
  const q = Number.parseFloat(litres);
  const r = Number.parseFloat(rate);
  if (!Number.isFinite(q) || !Number.isFinite(r) || q <= 0 || r <= 0) {
    return "";
  }
  return (q * r).toFixed(2);
}

function formatInr(value: string): string {
  const n = Number.parseFloat(value);
  if (!Number.isFinite(n)) {
    return value;
  }
  return new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(n);
}

export function MilkSalesPanel() {
  const queryClient = useQueryClient();
  const farmDate = farmToday();

  const customers = useQuery({
    queryKey: ["milk-customers"],
    queryFn: () => clientRequest<MilkCustomer[]>(backendPath("milk-customers?page=1&page_size=200")),
  });

  const sales = useQuery({
    queryKey: ["milk-sales", farmDate],
    queryFn: () =>
      clientRequest<MilkSale[]>(backendPath(`milk-sales?page=1&page_size=100&farm_date=${farmDate}`)),
  });

  const [buyerMode, setBuyerMode] = useState<"existing" | "new">("existing");
  const [customerId, setCustomerId] = useState("");
  const [newName, setNewName] = useState("");
  const [newPhone, setNewPhone] = useState("");
  const [newKind, setNewKind] = useState<(typeof customerKinds)[number]>("HOUSEHOLD");
  const [quantity, setQuantity] = useState("");
  const [rate, setRate] = useState("");
  const [paymentMethod, setPaymentMethod] = useState<(typeof paymentMethods)[number]>("CASH");
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editVersion, setEditVersion] = useState(1);

  const total = useMemo(() => parseTotal(quantity, rate), [quantity, rate]);

  const customerList = customers.data?.data ?? [];
  const selectedCustomerId = customerId || customerList[0]?.id || "";

  function resetForm() {
    setQuantity("");
    setRate("");
    setNotes("");
    setEditingId(null);
    setFormError(null);
  }

  function loadSaleIntoForm(sale: MilkSale) {
    setBuyerMode("existing");
    setCustomerId(sale.customer_id);
    setQuantity(sale.quantity_litres);
    setRate(sale.rate_per_litre_inr);
    setPaymentMethod(sale.payment_method as (typeof paymentMethods)[number]);
    setNotes(sale.notes ?? "");
    setEditingId(sale.id);
    setEditVersion(sale.version);
    setSavedMessage(null);
    setFormError(null);
  }

  const createCustomer = useMutation({
    mutationFn: (body: { name: string; phone: string; customer_kind: string; notes: string }) =>
      clientRequest<MilkCustomer>(
        backendPath("milk-customers"),
        withIdempotencyKey(nextIdempotencyKey(), {
          method: "POST",
          body: JSON.stringify(body),
        }),
      ),
  });

  const createSale = useMutation({
    mutationFn: (body: Record<string, string>) =>
      clientRequest<MilkSale>(
        backendPath("milk-sales"),
        withIdempotencyKey(nextIdempotencyKey(), {
          method: "POST",
          body: JSON.stringify(body),
        }),
      ),
  });

  const updateSale = useMutation({
    mutationFn: ({ id, body }: { id: string; body: Record<string, string | number> }) =>
      clientRequest<MilkSale>(backendPath(`milk-sales/${id}`), {
        method: "PATCH",
        body: JSON.stringify(body),
      }),
  });

  async function handleSubmit() {
    setFormError(null);
    setSavedMessage(null);
    try {
      let resolvedCustomerId = selectedCustomerId;
      if (buyerMode === "new") {
        if (!newName.trim()) {
          setFormError("Enter buyer name.");
          return;
        }
        const created = await createCustomer.mutateAsync({
          name: newName.trim(),
          phone: newPhone.trim(),
          customer_kind: newKind,
          notes: "",
        });
        resolvedCustomerId = created.data.id;
        await queryClient.invalidateQueries({ queryKey: ["milk-customers"] });
      }
      if (!resolvedCustomerId) {
        setFormError("Choose or add a buyer.");
        return;
      }
      if (!quantity.trim() || !rate.trim()) {
        setFormError("Enter litres sold and rate per litre (₹).");
        return;
      }

      if (editingId) {
        await updateSale.mutateAsync({
          id: editingId,
          body: {
            quantity_litres: quantity.trim(),
            rate_per_litre_inr: rate.trim(),
            payment_method: paymentMethod,
            notes: notes.trim(),
            version: editVersion,
          },
        });
        setSavedMessage("Sale updated.");
      } else {
        await createSale.mutateAsync({
          customer_id: resolvedCustomerId,
          quantity_litres: quantity.trim(),
          rate_per_litre_inr: rate.trim(),
          payment_method: paymentMethod,
          notes: notes.trim(),
        });
        setSavedMessage("Sale recorded.");
      }
      await queryClient.invalidateQueries({ queryKey: ["milk-sales", farmDate] });
      resetForm();
    } catch (error) {
      if (error instanceof ApiError) {
        setFormError(error.message);
      } else if (error instanceof Error) {
        setFormError(error.message);
      } else {
        setFormError("Could not save sale.");
      }
    }
  }

  const pending = createCustomer.isPending || createSale.isPending || updateSale.isPending;

  if (customers.isLoading || sales.isLoading) {
    return <LoadingPanel message="Loading buyers and today's sales…" />;
  }
  if (customers.isError || sales.isError) {
    return <ErrorPanel title="Milk sales unavailable" message="Could not load milk sales data." />;
  }

  const todaySales = sales.data?.data ?? [];

  return (
    <div className="space-y-6">
      <CollapsibleSection title="Record milk sale" icon={IndianRupee} defaultOpen>
        <p className="mb-4 text-sm leading-6 text-[#63666A]">
          Who bought milk today, how many litres, and at what rate (₹/litre). Add a new buyer or pick an existing one.
        </p>
        <FormMessages error={formError} saved={savedMessage} />
        <fieldset className="mb-4 space-y-2">
          <legend className="text-sm font-medium text-[#00313C]">Buyer</legend>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="radio"
              name="buyerMode"
              checked={buyerMode === "existing"}
              onChange={() => setBuyerMode("existing")}
            />
            Existing buyer
          </label>
          <label className="flex items-center gap-2 text-sm">
            <input
              type="radio"
              name="buyerMode"
              checked={buyerMode === "new"}
              onChange={() => setBuyerMode("new")}
              disabled={Boolean(editingId)}
            />
            New buyer (name &amp; phone)
          </label>
        </fieldset>

        {buyerMode === "existing" ? (
          <label className="form-field block">
            <span>Buyer</span>
            <select
              className={inputClass}
              value={selectedCustomerId}
              onChange={(e) => setCustomerId(e.target.value)}
              disabled={Boolean(editingId)}
            >
              <option value="">Select buyer</option>
              {customerList.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.phone ? `${c.name} · ${c.phone}` : c.name}
                </option>
              ))}
            </select>
          </label>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="form-field">
              <span>Name</span>
              <input className={inputClass} value={newName} onChange={(e) => setNewName(e.target.value)} />
            </label>
            <label className="form-field">
              <span>Phone</span>
              <input className={inputClass} value={newPhone} onChange={(e) => setNewPhone(e.target.value)} />
            </label>
            <label className="form-field sm:col-span-2">
              <span>Type</span>
              <select className={inputClass} value={newKind} onChange={(e) => setNewKind(e.target.value as typeof newKind)}>
                {customerKinds.map((kind) => (
                  <option key={kind} value={kind}>
                    {displayLabel(kind)}
                  </option>
                ))}
              </select>
            </label>
          </div>
        )}

        <div className="mt-4 grid gap-4 sm:grid-cols-2">
          <label className="form-field">
            <span>Litres sold</span>
            <input className={inputClass} inputMode="decimal" value={quantity} onChange={(e) => setQuantity(e.target.value)} />
          </label>
          <label className="form-field">
            <span>Rate per litre (₹)</span>
            <input className={inputClass} inputMode="decimal" value={rate} onChange={(e) => setRate(e.target.value)} />
          </label>
          <label className="form-field">
            <span>Payment</span>
            <select
              className={inputClass}
              value={paymentMethod}
              onChange={(e) => setPaymentMethod(e.target.value as typeof paymentMethod)}
            >
              {paymentMethods.map((m) => (
                <option key={m} value={m}>
                  {displayLabel(m)}
                </option>
              ))}
            </select>
          </label>
          <label className="form-field">
            <span>Total (auto)</span>
            <input className={inputClass} readOnly value={total ? formatInr(total) : "—"} />
          </label>
          <label className="form-field sm:col-span-2">
            <span>Notes (optional)</span>
            <input className={inputClass} value={notes} onChange={(e) => setNotes(e.target.value)} />
          </label>
        </div>

        <div className="mt-4 flex flex-wrap gap-3">
          <ActionButton icon={Send} onClick={handleSubmit} disabled={pending}>
            {editingId ? "Update sale" : "Save sale"}
          </ActionButton>
          {editingId ? (
            <ActionButton className="btn btn-secondary" onClick={resetForm}>
              Cancel edit
            </ActionButton>
          ) : null}
        </div>
      </CollapsibleSection>

      {todaySales.length === 0 ? (
        <EmptyPanel title="No sales today yet" message="Recorded sales for today appear here. You can edit them until midnight (farm date)." />
      ) : (
        <CollapsibleSection title="Today's sales (editable today)" icon={IndianRupee} defaultOpen>
          <div className="overflow-x-auto rounded-2xl border border-[#E8ECEE]">
            <table className="w-full min-w-[36rem] text-left text-sm">
              <thead className="bg-[#F4F7F8] text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Buyer</th>
                  <th className="px-4 py-3 font-medium">Litres</th>
                  <th className="px-4 py-3 font-medium">Rate</th>
                  <th className="px-4 py-3 font-medium">Total</th>
                  <th className="px-4 py-3 font-medium">Pay</th>
                  <th className="px-4 py-3 font-medium">Action</th>
                </tr>
              </thead>
              <tbody>
                {todaySales.map((sale) => (
                  <tr key={sale.id} className="border-t border-[#E8ECEE]">
                    <td className="px-4 py-3">
                      <p className="font-medium text-[#00313C]">{sale.customer_name}</p>
                      {sale.customer_phone ? (
                        <p className="text-xs text-[#63666A]">{sale.customer_phone}</p>
                      ) : null}
                    </td>
                    <td className="px-4 py-3">{sale.quantity_litres}</td>
                    <td className="px-4 py-3">₹{sale.rate_per_litre_inr}</td>
                    <td className="px-4 py-3">{formatInr(sale.total_inr)}</td>
                    <td className="px-4 py-3">{displayLabel(sale.payment_method)}</td>
                    <td className="px-4 py-3">
                      <button
                        type="button"
                        className="inline-flex items-center gap-1 text-sm font-medium text-[#00B2A9]"
                        onClick={() => loadSaleIntoForm(sale)}
                      >
                        <Pencil className="h-4 w-4" aria-hidden />
                        Edit
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CollapsibleSection>
      )}
    </div>
  );
}

function FormMessages({ error, saved }: { error: string | null; saved: string | null }) {
  if (!error && !saved) {
    return null;
  }
  return (
    <div className="mb-4 space-y-2">
      {error ? <p className="text-sm text-[#C8102E]">{error}</p> : null}
      {saved ? <p className="text-sm text-[#007A5E]">{saved}</p> : null}
    </div>
  );
}
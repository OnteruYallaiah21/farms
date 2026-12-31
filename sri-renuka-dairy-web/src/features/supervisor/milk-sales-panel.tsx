"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Filter, IndianRupee, Pencil, Send } from "lucide-react";
import { useMemo, useState } from "react";

import { ActionButton } from "@/components/action-button";
import { CollapsibleSection } from "@/components/collapsible-section";
import { EmptyPanel, ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { MilkSaleEditDialog } from "@/features/supervisor/milk-sale-edit-dialog";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { MilkCustomer, MilkSale } from "@/lib/api/types";
import { displayLabel } from "@/lib/labels";
import { picklistChoiceLabel, picklistDisplayByPicklist, picklistItems } from "@/lib/picklists";

const inputClass = "form-control";
const farmTimeZone = "Asia/Kolkata";

const customerKindOptions = picklistItems("customerKind");
type CustomerKind = (typeof customerKindOptions)[number]["value"];
type CustomerKindFilter = CustomerKind | "ALL";
const paymentMethods = ["CASH", "UPI", "BANK"] as const;
type PaymentMethod = (typeof paymentMethods)[number];

function farmToday(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: farmTimeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date());
}

function shiftIsoDate(isoDate: string, days: number): string {
  const [year, month, day] = isoDate.split("-").map(Number);
  const shifted = new Date(Date.UTC(year, month - 1, day + days));
  return shifted.toISOString().slice(0, 10);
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

function isPaymentMethod(value: string): value is PaymentMethod {
  return (paymentMethods as readonly string[]).includes(value);
}

export function MilkSalesPanel() {
  const queryClient = useQueryClient();
  const farmDate = farmToday();
  const yesterdayDate = shiftIsoDate(farmDate, -1);

  const [customerKindFilter, setCustomerKindFilter] = useState<CustomerKindFilter>("HOUSEHOLD");
  const [customerMode, setCustomerMode] = useState<"existing" | "new">("existing");
  const [customerId, setCustomerId] = useState("");
  const [newName, setNewName] = useState("");
  const [newPhone, setNewPhone] = useState("");
  const [newKind, setNewKind] = useState<CustomerKind>("HOUSEHOLD");
  const [quantityOverride, setQuantityOverride] = useState<string | null>(null);
  const [rateOverride, setRateOverride] = useState<string | null>(null);
  const [paymentOverride, setPaymentOverride] = useState<PaymentMethod | null>(null);
  const [notes, setNotes] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const [saleToEdit, setSaleToEdit] = useState<MilkSale | null>(null);

  const customers = useQuery({
    queryKey: ["milk-customers"],
    queryFn: () => clientRequest<MilkCustomer[]>(backendPath("milk-customers?page=1&page_size=100")),
  });

  const sales = useQuery({
    queryKey: ["milk-sales", farmDate],
    queryFn: () =>
      clientRequest<MilkSale[]>(backendPath(`milk-sales?page=1&page_size=100&farm_date=${farmDate}`)),
  });

  const yesterdaySales = useQuery({
    queryKey: ["milk-sales", yesterdayDate],
    queryFn: () =>
      clientRequest<MilkSale[]>(backendPath(`milk-sales?page=1&page_size=100&farm_date=${yesterdayDate}`)),
  });

  const customerList = useMemo(() => customers.data?.data ?? [], [customers.data]);
  const todaySales = useMemo(() => sales.data?.data ?? [], [sales.data]);
  const yesterdaySalesList = useMemo(() => yesterdaySales.data?.data ?? [], [yesterdaySales.data]);

  const filteredCustomers = useMemo(() => {
    if (customerKindFilter === "ALL") {
      return customerList;
    }
    return customerList.filter((customer) => customer.customer_kind === customerKindFilter);
  }, [customerKindFilter, customerList]);

  const filteredTodaySales = useMemo(() => {
    if (customerKindFilter === "ALL") {
      return todaySales;
    }
    return todaySales.filter((sale) => sale.customer_kind === customerKindFilter);
  }, [customerKindFilter, todaySales]);

  const selectedCustomerId = useMemo(() => {
    if (!customerId) {
      return "";
    }
    return filteredCustomers.some((customer) => customer.id === customerId) ? customerId : "";
  }, [customerId, filteredCustomers]);

  const cachedYesterdaySale = useMemo(() => {
    if (customerMode !== "existing" || !selectedCustomerId) {
      return undefined;
    }
    return yesterdaySalesList.find((sale) => sale.customer_id === selectedCustomerId);
  }, [customerMode, selectedCustomerId, yesterdaySalesList]);

  const yesterdayTotalPages = yesterdaySales.data?.pagination?.total_pages ?? 1;
  const needsCustomerYesterdayLookup =
    customerMode === "existing" &&
    Boolean(selectedCustomerId) &&
    !cachedYesterdaySale &&
    yesterdayTotalPages > 1;

  const customerYesterdaySaleQuery = useQuery({
    queryKey: ["milk-sales", yesterdayDate, "customer", selectedCustomerId],
    queryFn: () =>
      clientRequest<MilkSale[]>(
        backendPath(`milk-sales?page=1&page_size=1&farm_date=${yesterdayDate}&customer_id=${selectedCustomerId}`),
      ),
    enabled: needsCustomerYesterdayLookup,
  });

  const yesterdaySale = cachedYesterdaySale ?? (needsCustomerYesterdayLookup ? customerYesterdaySaleQuery.data?.data?.[0] : undefined);
  const yesterdayLookupLoading =
    customerMode === "existing" &&
    Boolean(selectedCustomerId) &&
    (yesterdaySales.isLoading || (needsCustomerYesterdayLookup && customerYesterdaySaleQuery.isLoading));

  const quantity =
    quantityOverride ?? (customerMode === "existing" ? yesterdaySale?.quantity_litres ?? "" : "");
  const rate =
    rateOverride ?? (customerMode === "existing" ? yesterdaySale?.rate_per_litre_inr ?? "" : "");
  const paymentMethod: PaymentMethod =
    paymentOverride ??
    (customerMode === "existing" && yesterdaySale && isPaymentMethod(yesterdaySale.payment_method)
      ? yesterdaySale.payment_method
      : "CASH");

  const autoFillHint = useMemo(() => {
    if (customerMode !== "existing" || !selectedCustomerId) {
      return null;
    }
    if (yesterdayLookupLoading) {
      return `Checking yesterday's sale (${yesterdayDate})…`;
    }
    if (yesterdaySale) {
      return `Pre-filled from yesterday (${yesterdayDate}): ${yesterdaySale.quantity_litres} L at ₹${yesterdaySale.rate_per_litre_inr}/L · ${displayLabel(yesterdaySale.payment_method)}.`;
    }
    return `No sale recorded yesterday (${yesterdayDate}) for this customer.`;
  }, [customerMode, selectedCustomerId, yesterdayDate, yesterdayLookupLoading, yesterdaySale]);

  const total = useMemo(() => parseTotal(quantity, rate), [quantity, rate]);

  const activeKindLabel =
    customerKindFilter === "ALL"
      ? "All customer types"
      : (picklistDisplayByPicklist("customerKind", customerKindFilter) ?? customerKindFilter);

  function clearDrafts() {
    setQuantityOverride(null);
    setRateOverride(null);
    setPaymentOverride(null);
    setNotes("");
  }

  function handleCustomerKindFilterChange(nextFilter: CustomerKindFilter) {
    setCustomerKindFilter(nextFilter);
    setCustomerId("");
    clearDrafts();
    setFormError(null);
    if (nextFilter !== "ALL") {
      setNewKind(nextFilter);
    }
  }

  function handleCustomerModeChange(nextMode: "existing" | "new") {
    setCustomerMode(nextMode);
    setFormError(null);
    setSavedMessage(null);
    if (nextMode === "new" && customerKindFilter !== "ALL") {
      setNewKind(customerKindFilter);
    }
  }

  function handleSelectCustomer(nextId: string) {
    setCustomerId(nextId);
    clearDrafts();
    setFormError(null);
    setSavedMessage(null);
  }

  function resetForm() {
    setCustomerId("");
    setNewName("");
    setNewPhone("");
    clearDrafts();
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

  async function handleSubmit() {
    setFormError(null);
    setSavedMessage(null);
    try {
      let resolvedCustomerId = selectedCustomerId;
      if (customerMode === "new") {
        if (!newName.trim()) {
          setFormError("Enter customer name.");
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
        if (customerKindFilter !== "ALL" && customerKindFilter !== newKind) {
          setCustomerKindFilter(newKind);
        }
      }
      if (!resolvedCustomerId) {
        setFormError("Choose or add a customer.");
        return;
      }
      if (!quantity.trim() || !rate.trim()) {
        setFormError("Enter litres sold and rate per litre (₹).");
        return;
      }

      await createSale.mutateAsync({
        customer_id: resolvedCustomerId,
        quantity_litres: quantity.trim(),
        rate_per_litre_inr: rate.trim(),
        payment_method: paymentMethod,
        notes: notes.trim(),
      });
      setSavedMessage("Sale recorded.");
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

  const pending = createCustomer.isPending || createSale.isPending;

  if (customers.isLoading || sales.isLoading) {
    return <LoadingPanel message="Loading customers and today's sales…" />;
  }
  if (customers.isError || sales.isError) {
    return <ErrorPanel title="Milk sales unavailable" message="Could not load milk sales data." />;
  }

  return (
    <div className="space-y-6">
      <CollapsibleSection title="Filters" icon={Filter} defaultOpen>
        <div className="grid gap-4 sm:grid-cols-2 sm:items-end">
          <label className="form-field block">
            <span>Customer type</span>
            <select
              className={inputClass}
              value={customerKindFilter}
              onChange={(e) => handleCustomerKindFilterChange(e.target.value as CustomerKindFilter)}
            >
              {customerKindOptions.map((entry) => (
                <option key={entry.value} value={entry.value}>
                  {picklistChoiceLabel(entry)}
                </option>
              ))}
              <option value="ALL">All customer types</option>
            </select>
          </label>
          <fieldset className="space-y-2 sm:pb-1">
            <legend className="text-sm font-medium text-[#00313C]">Customer</legend>
            <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="radio"
                  name="customerMode"
                  checked={customerMode === "existing"}
                  onChange={() => handleCustomerModeChange("existing")}
                />
                Existing customer
              </label>
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="radio"
                  name="customerMode"
                  checked={customerMode === "new"}
                  onChange={() => handleCustomerModeChange("new")}
                />
                New customer (name &amp; phone)
              </label>
            </div>
          </fieldset>
          <p className="text-sm text-[#63666A] sm:col-span-2">
            Showing <strong className="font-medium text-[#00313C]">{activeKindLabel}</strong> ·{" "}
            {filteredCustomers.length} {filteredCustomers.length === 1 ? "customer" : "customers"} ·{" "}
            {filteredTodaySales.length} {filteredTodaySales.length === 1 ? "sale" : "sales"} today
          </p>
        </div>
      </CollapsibleSection>

      <CollapsibleSection title="Record milk sale" icon={IndianRupee} defaultOpen>
        <p className="mb-4 text-sm leading-6 text-[#63666A]">
          Who bought milk today, how many litres, and at what rate (₹/litre). Pick an existing customer to auto-fill yesterday&apos;s values, or add a new customer.
        </p>
        <FormMessages error={formError} saved={savedMessage} />

        {customerMode === "existing" ? (
          <div className="space-y-2">
            <label className="form-field block">
              <span>Customer</span>
              <select
                className={inputClass}
                value={selectedCustomerId}
                onChange={(e) => handleSelectCustomer(e.target.value)}
              >
                <option value="">
                  {filteredCustomers.length === 0 ? "No customers for this type" : "Select customer"}
                </option>
                {filteredCustomers.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.phone ? `${c.name} · ${c.phone}` : c.name}
                  </option>
                ))}
              </select>
            </label>
            {filteredCustomers.length === 0 ? (
              <p className="text-xs text-[#63666A]">
                No customers found under {activeKindLabel}. Change the Customer type filter above or add a new customer.
              </p>
            ) : null}
            {autoFillHint ? <p className="text-xs text-[#007A5E]">{autoFillHint}</p> : null}
          </div>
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
              <span>Customer type</span>
              <select className={inputClass} value={newKind} onChange={(e) => setNewKind(e.target.value as CustomerKind)}>
                {customerKindOptions.map((entry) => (
                  <option key={entry.value} value={entry.value}>
                    {picklistChoiceLabel(entry)}
                  </option>
                ))}
              </select>
            </label>
          </div>
        )}

        <div className="mt-4 grid gap-4 sm:grid-cols-2">
          <label className="form-field">
            <span>Litres sold</span>
            <input className={inputClass} inputMode="decimal" value={quantity} onChange={(e) => setQuantityOverride(e.target.value)} />
          </label>
          <label className="form-field">
            <span>Rate per litre (₹)</span>
            <input className={inputClass} inputMode="decimal" value={rate} onChange={(e) => setRateOverride(e.target.value)} />
          </label>
          <label className="form-field">
            <span>Payment</span>
            <select
              className={inputClass}
              value={paymentMethod}
              onChange={(e) => setPaymentOverride(e.target.value as PaymentMethod)}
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

        <div className="mt-4 flex flex-wrap items-center gap-3">
          <ActionButton
            type="button"
            icon={Send}
            onClick={handleSubmit}
            loading={pending}
            loadingLabel="Saving…"
            className="btn btn-brand w-full sm:w-auto"
          >
            Save sale
          </ActionButton>
        </div>
      </CollapsibleSection>

      {todaySales.length === 0 ? (
        <EmptyPanel title="No sales today yet" message="Recorded sales for today appear here. You can edit them until midnight (farm date)." />
      ) : filteredTodaySales.length === 0 ? (
        <EmptyPanel
          title={`No sales today for ${activeKindLabel}`}
          message="Change the Customer type filter above to view today's sales for other customer types."
        />
      ) : (
        <CollapsibleSection title="Today's sales (editable today)" icon={IndianRupee} defaultOpen>
          <div className="overflow-x-auto rounded-2xl border border-[#E8ECEE]">
            <table className="w-full min-w-[36rem] text-left text-sm">
              <thead className="bg-[#F4F7F8] text-[#63666A]">
                <tr>
                  <th className="px-4 py-3 font-medium">Customer</th>
                  <th className="px-4 py-3 font-medium">Litres</th>
                  <th className="px-4 py-3 font-medium">Rate</th>
                  <th className="px-4 py-3 font-medium">Total</th>
                  <th className="px-4 py-3 font-medium">Pay</th>
                  <th className="px-4 py-3 font-medium">Action</th>
                </tr>
              </thead>
              <tbody>
                {filteredTodaySales.map((sale) => (
                  <tr key={sale.id} className="border-t border-[#E8ECEE]">
                    <td className="px-4 py-3">
                      <p className="font-medium text-[#00313C]">{sale.customer_name}</p>
                      {sale.customer_phone ? (
                        <p className="text-xs text-[#63666A]">{sale.customer_phone}</p>
                      ) : null}
                      {customerKindFilter === "ALL" ? (
                        <p className="text-xs text-[#63666A]">
                          {picklistDisplayByPicklist("customerKind", sale.customer_kind) ?? sale.customer_kind}
                        </p>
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
                        title={`Edit sale for ${sale.customer_name}`}
                        onClick={() => setSaleToEdit(sale)}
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
      <MilkSaleEditDialog sale={saleToEdit} farmDate={farmDate} onClose={() => setSaleToEdit(null)} />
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

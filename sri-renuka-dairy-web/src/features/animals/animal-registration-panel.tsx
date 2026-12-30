"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { BadgeIndianRupee, IdCard, Save } from "lucide-react";
import { useMemo, useRef, useState } from "react";

import {
  ageAtDate,
  dobFromAge,
  parseNonNegativeInt,
  yearMonthToYmd,
  ymdToYearMonth,
} from "@/lib/animals/age-dob";

import { ActionButton } from "@/components/action-button";
import { BreedField } from "@/components/breed-field";
import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { PicklistOptions } from "@/components/picklist-options";
import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import type { Animal, Shed } from "@/lib/api/types";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";

const inputClass = "form-control";

function todayLocal(): string {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

function isRegistrationShed(shed: Shed): boolean {
  return !/calf\s*pen/i.test(shed.name);
}

function FieldLabel({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="form-label block space-y-1">
      <span className="text-sm font-medium text-[#00313C]">{label}</span>
      {children}
    </label>
  );
}

export function AnimalRegistrationPanel() {
  const queryClient = useQueryClient();
  const sheds = useQuery({
    queryKey: ["sheds"],
    queryFn: () => clientRequest<Shed[]>(backendPath("sheds")),
  });

  const [earTag, setEarTag] = useState("");
  const [name, setName] = useState("");
  const [species, setSpecies] = useState("BUFFALO");
  const [sex, setSex] = useState("FEMALE");
  const [breed, setBreed] = useState("");
  const [lifeStage, setLifeStage] = useState("ADULT");
  const [dob, setDob] = useState("");
  const [ageYears, setAgeYears] = useState("");
  const [ageMonths, setAgeMonths] = useState("");
  const [birthMonth, setBirthMonth] = useState("");
  const [origin, setOrigin] = useState("PURCHASED");
  const [arrivalDate, setArrivalDate] = useState(todayLocal);
  const [colour, setColour] = useState("");
  const [marks, setMarks] = useState("");
  const [weight, setWeight] = useState("");
  const [eligibility, setEligibility] = useState("PENDING");
  const [purchaseDate, setPurchaseDate] = useState(todayLocal);
  const [sellerName, setSellerName] = useState("");
  const [sellerVillage, setSellerVillage] = useState("");
  const [price, setPrice] = useState("");
  const [invoiceNo, setInvoiceNo] = useState("");
  const [transportCost, setTransportCost] = useState("");
  const [paidAmount, setPaidAmount] = useState("");
  const [paidMethod, setPaidMethod] = useState("CASH");
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const animalRequestKey = useRef<string | null>(null);

  const shedList = useMemo(
    () => (sheds.data?.data ?? []).filter(isRegistrationShed),
    [sheds.data],
  );
  const defaultShedId = useMemo(() => {
    const main = shedList.find((shed) => /main\s*shed/i.test(shed.name));
    return main?.id ?? shedList[0]?.id ?? "";
  }, [shedList]);

  const ageAsOfDate = arrivalDate;

  function applyDobToAge(nextDob: string) {
    if (!nextDob) {
      setAgeYears("");
      setAgeMonths("");
      setBirthMonth("");
      return;
    }
    const age = ageAtDate(nextDob, ageAsOfDate);
    setAgeYears(age.years);
    setAgeMonths(age.months);
    setBirthMonth(ymdToYearMonth(nextDob));
  }

  function applyAgeToDob(yearsStr: string, monthsStr: string) {
    if (!yearsStr && !monthsStr) {
      setDob("");
      setBirthMonth("");
      return;
    }
    const years = parseNonNegativeInt(yearsStr);
    const months = Math.min(11, parseNonNegativeInt(monthsStr));
    const estimated = dobFromAge(ageAsOfDate, years, months);
    if (estimated) {
      setDob(estimated);
      setBirthMonth(ymdToYearMonth(estimated));
    }
  }

  function onDobChange(nextDob: string) {
    setDob(nextDob);
    applyDobToAge(nextDob);
  }

  function onBirthMonthChange(ym: string) {
    setBirthMonth(ym);
    const nextDob = yearMonthToYmd(ym);
    if (nextDob) {
      setDob(nextDob);
      const age = ageAtDate(nextDob, ageAsOfDate);
      setAgeYears(age.years);
      setAgeMonths(age.months);
    } else {
      setDob("");
      setAgeYears("");
      setAgeMonths("");
    }
  }

  function onAgeYearsChange(value: string) {
    const digits = value.replace(/\D/g, "");
    setAgeYears(digits);
    applyAgeToDob(digits, ageMonths);
  }

  function onAgeMonthsChange(value: string) {
    let digits = value.replace(/\D/g, "");
    if (digits !== "") {
      const n = Math.min(11, parseNonNegativeInt(digits));
      digits = String(n);
    }
    setAgeMonths(digits);
    applyAgeToDob(ageYears, digits);
  }

  function onArrivalDateChange(nextArrival: string) {
    setArrivalDate(nextArrival);
    if (dob) {
      const age = ageAtDate(dob, nextArrival);
      setAgeYears(age.years);
      setAgeMonths(age.months);
    } else if (ageYears || ageMonths) {
      applyAgeToDob(ageYears, ageMonths);
    }
  }

  const createAnimal = useMutation({
    mutationFn: () => {
      const payload: Record<string, unknown> = {
        ear_tag: earTag,
        name,
        species,
        sex,
        breed,
        life_stage: lifeStage,
        dob: dob || undefined,
        origin,
        arrival_date: arrivalDate,
        age_as_of: !dob && (ageYears || ageMonths) ? ageAsOfDate : undefined,
        shed_id: defaultShedId,
        colour,
        marks,
        initial_weight_kg: weight,
        milk_eligibility: eligibility,
      };
      if (ageYears) payload.age_years = Number(ageYears);
      if (ageMonths) payload.age_months = Number(ageMonths);
      if (origin === "PURCHASED") {
        payload.purchase = {
          purchase_date: purchaseDate,
          seller_name: sellerName,
          seller_village: sellerVillage,
          price_inr: price,
          invoice_no: invoiceNo,
          extra_costs: transportCost ? [{ type: "TRANSPORT", amount_inr: transportCost }] : [],
          payment: paidAmount
            ? {
                amount_inr: paidAmount,
                method: paidMethod,
                paid_at: purchaseDate,
                payee: sellerName,
              }
            : undefined,
        };
      }
      if (!animalRequestKey.current) {
        animalRequestKey.current = nextIdempotencyKey();
      }
      return clientRequest<Animal>(
        backendPath("animals"),
        withIdempotencyKey(animalRequestKey.current, {
          method: "POST",
          body: JSON.stringify(payload),
        }),
      );
    },
    onSuccess: async (result) => {
      animalRequestKey.current = null;
      setSavedMessage(`Saved ${result.data.animal_no}.`);
      setFormError(null);
      setEarTag("");
      setName("");
      setBreed("");
      setSellerName("");
      setSellerVillage("");
      setPrice("");
      setInvoiceNo("");
      setTransportCost("");
      setPaidAmount("");
      setDob("");
      setAgeYears("");
      setAgeMonths("");
      setBirthMonth("");
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
    },
    onError: (error) => {
      setSavedMessage(null);
      setFormError(error instanceof ApiError ? error.message : "Animal could not be saved");
    },
  });

  if (sheds.isLoading) {
    return <LoadingPanel message="Loading registration…" />;
  }
  if (sheds.isError) {
    return <ErrorPanel title="Registration unavailable" message={sheds.error.message} />;
  }

  const nextNoHint = species === "CATTLE" ? "CT-001" : "BF-001";

  return (
    <div className="space-y-4">
      <div>
        <h2 className="font-serif text-xl text-[#00313C]">Register new animal</h2>
        <p className="mt-1 text-sm text-[#63666A]">
          Section 1 — animal profile. Section 2 — private purchase details (admin only, when origin is purchased).
        </p>
      </div>
      <form
        className="space-y-6"
        onSubmit={(event) => {
          event.preventDefault();
          if (!defaultShedId) {
            setFormError("No shed is set up on the farm. Add a shed in farm settings before registering animals.");
            return;
          }
          if (origin === "PURCHASED" && (!sellerName.trim() || !price.trim())) {
            setFormError("Purchase information needs seller name and price when origin is purchased.");
            return;
          }
          if (!dob && !ageYears && !ageMonths) {
            setFormError("Enter date of birth, birth month, or age in years and months.");
            return;
          }
          createAnimal.mutate();
        }}
      >
        <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#00786C] p-5">
          <div className="flex items-start gap-3">
            <ColoredIconBadge icon={IdCard} colors={moduleIconColors.animals} size={20} className="h-11 w-11" />
            <div>
              <h3 className="font-serif text-lg text-[#00313C]">Animal information</h3>
              <p className="text-sm text-[#63666A]">Identity, arrival, and milk status · జంతువు వివరాలు</p>
            </div>
          </div>

          <p className="rounded-xl bg-[#F4F7F8] px-3 py-3 text-sm text-[#00313C]">
            Next number follows species (for example {nextNoHint}).
          </p>

          <div className="grid gap-3 md:grid-cols-2">
            <FieldLabel label="Ear tag">
              <input className={inputClass} value={earTag} onChange={(event) => setEarTag(event.target.value)} />
            </FieldLabel>
            <FieldLabel label="Name">
              <input className={inputClass} value={name} onChange={(event) => setName(event.target.value)} />
            </FieldLabel>
            <FieldLabel label="Species · జాతి">
              <select className={inputClass} value={species} onChange={(event) => setSpecies(event.target.value)} aria-label="Species">
                <PicklistOptions list="species" />
              </select>
            </FieldLabel>
            <FieldLabel label="Sex · లింగం">
              <select className={inputClass} value={sex} onChange={(event) => setSex(event.target.value)} aria-label="Sex">
                <PicklistOptions list="sex" />
              </select>
            </FieldLabel>
            <BreedField species={species} value={breed} onChange={setBreed} className="md:col-span-2" />
            <FieldLabel label="Life stage · వయస్సు వర్గం">
              <select className={inputClass} value={lifeStage} onChange={(event) => setLifeStage(event.target.value)} aria-label="Life stage">
                <PicklistOptions list="lifeStage" />
              </select>
            </FieldLabel>
            <FieldLabel label="Date of birth (exact)">
              <input
                className={inputClass}
                type="date"
                value={dob}
                max={arrivalDate}
                onChange={(event) => onDobChange(event.target.value)}
              />
              <span className="form-field-meta mt-1 block text-xs">If known — age years and months update automatically.</span>
            </FieldLabel>
            <FieldLabel label="Birth month (estimated) · పుట్టిన నెల">
              <input
                className={inputClass}
                type="month"
                value={birthMonth}
                max={arrivalDate.slice(0, 7)}
                onChange={(event) => onBirthMonthChange(event.target.value)}
              />
              <span className="form-field-meta mt-1 block text-xs">Pick month when you know age but not the exact day.</span>
            </FieldLabel>
            <FieldLabel label="Age years · సంవత్సరాలు">
              <input
                className={inputClass}
                value={ageYears}
                onChange={(event) => onAgeYearsChange(event.target.value)}
                inputMode="numeric"
                placeholder="0"
              />
            </FieldLabel>
            <FieldLabel label="Age months · నెలలు">
              <input
                className={inputClass}
                value={ageMonths}
                onChange={(event) => onAgeMonthsChange(event.target.value)}
                inputMode="numeric"
                placeholder="0"
                maxLength={2}
              />
              <span className="form-field-meta mt-1 block text-xs">
                Age is calculated as of arrival date ({arrivalDate}). Changing years or months sets birth month
                automatically.
              </span>
            </FieldLabel>
            <FieldLabel label="Origin · ఎలా వచ్చింది">
              <select className={inputClass} value={origin} onChange={(event) => setOrigin(event.target.value)} aria-label="Origin">
                <PicklistOptions list="origin" />
              </select>
            </FieldLabel>
            <FieldLabel label="Arrival date">
              <input
                className={inputClass}
                type="date"
                value={arrivalDate}
                onChange={(event) => onArrivalDateChange(event.target.value)}
                required
              />
            </FieldLabel>
            <FieldLabel label="Colour">
              <input className={inputClass} value={colour} onChange={(event) => setColour(event.target.value)} />
            </FieldLabel>
            <FieldLabel label="Marks">
              <input className={inputClass} value={marks} onChange={(event) => setMarks(event.target.value)} />
            </FieldLabel>
            <FieldLabel label="Weight (kg)">
              <input className={inputClass} value={weight} onChange={(event) => setWeight(event.target.value)} inputMode="decimal" />
            </FieldLabel>
            <FieldLabel label="Milk eligibility · పాలు స్థితి">
              <select className={inputClass} value={eligibility} onChange={(event) => setEligibility(event.target.value)} aria-label="Milk eligibility">
                <PicklistOptions list="milkEligibility" />
              </select>
            </FieldLabel>
          </div>
        </section>

        {origin === "PURCHASED" ? (
          <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#E85D4C] p-5">
            <div className="flex items-start gap-3">
              <ColoredIconBadge icon={BadgeIndianRupee} colors={moduleIconColors.finance} size={20} className="h-11 w-11" />
              <div>
                <h3 className="font-serif text-lg text-[#00313C]">Purchase information</h3>
                <p className="text-sm text-[#63666A]">Private admin-only acquisition details · కొనుగోలు వివరాలు</p>
              </div>
            </div>
            <div className="grid gap-3 md:grid-cols-2">
              <FieldLabel label="Purchase date">
                <input
                  className={inputClass}
                  type="date"
                  value={purchaseDate}
                  onChange={(event) => setPurchaseDate(event.target.value)}
                  required
                />
              </FieldLabel>
              <FieldLabel label="Seller name">
                <input
                  className={inputClass}
                  value={sellerName}
                  onChange={(event) => setSellerName(event.target.value)}
                  required
                />
              </FieldLabel>
              <FieldLabel label="Seller village">
                <input className={inputClass} value={sellerVillage} onChange={(event) => setSellerVillage(event.target.value)} />
              </FieldLabel>
              <FieldLabel label="Price (INR)">
                <input className={inputClass} value={price} onChange={(event) => setPrice(event.target.value)} required inputMode="decimal" />
              </FieldLabel>
              <FieldLabel label="Invoice number">
                <input className={inputClass} value={invoiceNo} onChange={(event) => setInvoiceNo(event.target.value)} />
              </FieldLabel>
              <FieldLabel label="Transport cost (INR)">
                <input className={inputClass} value={transportCost} onChange={(event) => setTransportCost(event.target.value)} inputMode="decimal" />
              </FieldLabel>
              <FieldLabel label="Amount paid (INR)">
                <input className={inputClass} value={paidAmount} onChange={(event) => setPaidAmount(event.target.value)} inputMode="decimal" />
              </FieldLabel>
              <FieldLabel label="Payment method">
                <select className={inputClass} value={paidMethod} onChange={(event) => setPaidMethod(event.target.value)} aria-label="Payment method">
                  <PicklistOptions list="paymentMethod" />
                </select>
              </FieldLabel>
            </div>
          </section>
        ) : (
          <p className="text-sm text-[#63666A]">
            Purchase section is hidden when origin is &ldquo;Born here&rdquo;. Change origin to purchased to enter seller and price.
          </p>
        )}

        <div className="surface-card rounded-[1.6rem] p-5">
          <ActionButton
            type="submit"
            icon={Save}
            loading={createAnimal.isPending}
            loadingLabel="Saving…"
            className="btn btn-primary w-full sm:w-fit"
          >
            Save animal
          </ActionButton>
          {formError ? <p className="mt-3 text-sm text-[#9b3d2f]">{formError}</p> : null}
          {savedMessage ? <p className="mt-3 text-sm text-[#00B388]">{savedMessage}</p> : null}
        </div>
      </form>
    </div>
  );
}
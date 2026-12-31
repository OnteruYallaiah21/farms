"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Baby,
  BadgeIndianRupee,
  Cake,
  Calendar,
  CalendarCheck,
  CreditCard,
  FileText,
  ImagePlus,
  IdCard,
  IndianRupee,
  Layers,
  MapPin,
  Milk,
  Palette,
  PawPrint,
  Phone,
  Save,
  Scale,
  ScanSearch,
  Sparkles,
  Store,
  Tag,
  Truck,
  UserRound,
  Wallet,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useMemo, useRef, useState } from "react";

import {
  ageAtDate,
  parseNonNegativeInt,
} from "@/lib/animals/age-dob";

import { ActionButton } from "@/components/action-button";
import { BreedField } from "@/components/breed-field";
import { InteractiveDateOfBirthField } from "@/components/interactive-date-of-birth-field";
import { WeightField } from "@/components/weight-field";
import { ColoredIconBadge } from "@/components/colored-icon-badge";
import { PicklistOptions } from "@/components/picklist-options";
import { ErrorPanel, LoadingPanel } from "@/components/status-panel";
import { backendPath, clientRequest, nextIdempotencyKey, withIdempotencyKey } from "@/lib/api/client";
import { purchaseBillAccept } from "@/lib/api/purchase-attachments";
import { ApiError } from "@/lib/api/errors";
import type { Animal, Shed } from "@/lib/api/types";
import { moduleIconColors } from "@/lib/navigation/nav-icon-colors";

const inputClass = "form-control";
const defaultColour = "Black";
const defaultMarks = "None";
const defaultBreed = "Murrah";
const defaultAdultWeightKg = "450";
const defaultCalfWeightKg = "35";

function isPositiveWeight(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) {
    return true;
  }
  return /^(?:[1-9][0-9]*|0)(?:\.[0-9]{1,3})?$/.test(trimmed) && Number(trimmed) > 0;
}

function parseInrInput(raw: string): number {
  const trimmed = raw.trim();
  if (!trimmed) {
    return 0;
  }
  const value = Number(trimmed);
  return Number.isFinite(value) && value >= 0 ? value : 0;
}

function inrAmountString(total: number): string {
  if (total <= 0) {
    return "";
  }
  return Number.isInteger(total) ? String(total) : total.toFixed(2);
}

function todayLocal(): string {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

function isRegistrationShed(shed: Shed): boolean {
  return !/calf\s*pen/i.test(shed.name);
}

type FieldTone = {
  text: string;
  badge: string;
};

const fieldTones = {
  teal: { text: "text-[#00695C]", badge: "bg-[#E6F5F3] text-[#00786C]" },
  indigo: { text: "text-[#3730A3]", badge: "bg-[#EEF2FF] text-[#4338CA]" },
  sky: { text: "text-[#0369A1]", badge: "bg-[#E0F2FE] text-[#0284C7]" },
  emerald: { text: "text-[#047857]", badge: "bg-[#ECFDF5] text-[#059669]" },
  violet: { text: "text-[#6D28D9]", badge: "bg-[#F5F3FF] text-[#7C3AED]" },
  amber: { text: "text-[#B45309]", badge: "bg-[#FFFBEB] text-[#D97706]" },
  blue: { text: "text-[#1D4ED8]", badge: "bg-[#EFF6FF] text-[#2563EB]" },
  rose: { text: "text-[#BE123C]", badge: "bg-[#FFF1F2] text-[#E11D48]" },
  fuchsia: { text: "text-[#A21CAF]", badge: "bg-[#FDF4FF] text-[#C026D3]" },
  cyan: { text: "text-[#0E7490]", badge: "bg-[#ECFEFF] text-[#0891B2]" },
  orange: { text: "text-[#C2410C]", badge: "bg-[#FFF7ED] text-[#EA580C]" },
  slate: { text: "text-[#334155]", badge: "bg-[#F1F5F9] text-[#475569]" },
} satisfies Record<string, FieldTone>;

function ColoredFieldHeading({
  label,
  icon: Icon,
  tone,
}: {
  label: string;
  icon: LucideIcon;
  tone: FieldTone;
}) {
  return (
    <span className={`inline-flex items-center gap-2 text-sm font-semibold ${tone.text}`}>
      <span className={`inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-lg ${tone.badge}`}>
        <Icon size={14} aria-hidden />
      </span>
      <span>{label}</span>
    </span>
  );
}

function FieldLabel({
  label,
  icon,
  tone,
  children,
}: {
  label: string;
  icon?: LucideIcon;
  tone?: FieldTone;
  children: React.ReactNode;
}) {
  return (
    <label className="form-label block space-y-1.5">
      {icon && tone ? (
        <ColoredFieldHeading label={label} icon={IconOrFallback(icon)} tone={tone} />
      ) : (
        <span className="text-sm font-medium text-[#00313C]">{label}</span>
      )}
      {children}
    </label>
  );
}

function IconOrFallback(icon: LucideIcon): LucideIcon {
  return icon;
}

export function AnimalRegistrationPanel() {
  const queryClient = useQueryClient();
  const sheds = useQuery({
    queryKey: ["sheds"],
    queryFn: () => clientRequest<Shed[]>(backendPath("sheds")),
  });
  const herd = useQuery({
    queryKey: ["animals"],
    queryFn: () => clientRequest<Animal[]>(backendPath("animals?page=1&page_size=100")),
  });

  const [earTag, setEarTag] = useState("");
  const [name, setName] = useState("");
  const [species, setSpecies] = useState("BUFFALO");
  const [sex, setSex] = useState("FEMALE");
  const [breed, setBreed] = useState(defaultBreed);
  const [dob, setDob] = useState(todayLocal);
  const [origin, setOrigin] = useState("PURCHASED");
  const [damId, setDamId] = useState("");
  const [arrivalDate, setArrivalDate] = useState(todayLocal);
  const [colour, setColour] = useState(defaultColour);
  const [marks, setMarks] = useState(defaultMarks);
  const [weight, setWeight] = useState(defaultAdultWeightKg);
  const [eligibility, setEligibility] = useState("ELIGIBLE");
  const [purchaseDate, setPurchaseDate] = useState(todayLocal);
  const [sellerName, setSellerName] = useState("");
  const [sellerPhone, setSellerPhone] = useState("");
  const [sellerVillage, setSellerVillage] = useState("");
  const [price, setPrice] = useState("");
  const [invoiceNo, setInvoiceNo] = useState("");
  const [transportCost, setTransportCost] = useState("");
  const [paidMethod, setPaidMethod] = useState("CASH");
  const [purchaseBillFile, setPurchaseBillFile] = useState<File | null>(null);
  const isUpiPayment = paidMethod === "UPI";
  const [includeCalf, setIncludeCalf] = useState(true);
  const [calfName, setCalfName] = useState("");
  const [calfEarTag, setCalfEarTag] = useState("");
  const [calfSex, setCalfSex] = useState("FEMALE");
  const [calfOrigin, setCalfOrigin] = useState("BORN_HERE");
  const [calfDob, setCalfDob] = useState(todayLocal);
  const [calfColour, setCalfColour] = useState(defaultColour);
  const [calfMarks, setCalfMarks] = useState(defaultMarks);
  const [calfWeight, setCalfWeight] = useState(defaultCalfWeightKg);
  const [formError, setFormError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const animalRequestKey = useRef<string | null>(null);
  const calfRequestKey = useRef<string | null>(null);

  const allSheds = useMemo(() => sheds.data?.data ?? [], [sheds.data]);
  const shedList = useMemo(
    () => allSheds.filter(isRegistrationShed),
    [allSheds],
  );
  const calfPenShedId = useMemo(() => {
    const pen = allSheds.find((shed) => /calf\s*pen/i.test(shed.name));
    return pen?.id ?? "";
  }, [allSheds]);
  const defaultShedId = useMemo(() => {
    const main = shedList.find((shed) => /main\s*shed/i.test(shed.name));
    return main?.id ?? shedList[0]?.id ?? "";
  }, [shedList]);

  const totalInrPaid = useMemo(
    () => parseInrInput(price) + parseInrInput(transportCost),
    [price, transportCost],
  );
  const totalInrPaidLabel = totalInrPaid > 0 ? inrAmountString(totalInrPaid) : "";

  function onArrivalDateChange(nextArrival: string) {
    setArrivalDate(nextArrival);
    setDob(nextArrival);
    setCalfDob(nextArrival);
    setPurchaseDate(nextArrival);
  }

  function onSpeciesChange(nextSpecies: string) {
    setSpecies(nextSpecies);
    setBreed(nextSpecies === "BUFFALO" ? defaultBreed : "");
    setWeight(nextSpecies === "CATTLE" ? "400" : defaultAdultWeightKg);
  }

  function onColourChange(nextColour: string) {
    setColour(nextColour);
    setCalfColour(nextColour);
  }

  const createAnimal = useMutation({
    mutationFn: async () => {
      const derivedAge = dob ? ageAtDate(dob, arrivalDate) : null;
      const totalMonths = derivedAge
        ? parseNonNegativeInt(derivedAge.years) * 12 + parseNonNegativeInt(derivedAge.months)
        : 24;
      const derivedLifeStage =
        eligibility === "ELIGIBLE"
          ? "ADULT"
          : totalMonths < 12
            ? "CALF"
            : totalMonths < 24
              ? "GROWING"
              : "ADULT";
      const payload: Record<string, unknown> = {
        ear_tag: earTag,
        name,
        species,
        sex,
        breed,
        life_stage: derivedLifeStage,
        dob: dob || undefined,
        origin,
        arrival_date: arrivalDate,
        dam_id: origin === "BORN_HERE" && damId ? damId : undefined,
        shed_id: defaultShedId,
        colour,
        marks,
        initial_weight_kg: weight,
        milk_eligibility: eligibility,
      };
      if (origin === "PURCHASED") {
        const upiRef = isUpiPayment ? invoiceNo.trim() : "";
        payload.purchase = {
          purchase_date: purchaseDate,
          seller_name: sellerName,
          seller_phone: sellerPhone,
          seller_village: sellerVillage,
          price_inr: price,
          invoice_no: upiRef || undefined,
          extra_costs: transportCost ? [{ type: "TRANSPORT", amount_inr: transportCost }] : [],
          payment:
            totalInrPaid > 0
              ? {
                  amount_inr: inrAmountString(totalInrPaid),
                  method: paidMethod,
                  paid_at: purchaseDate,
                  payee: sellerName,
                  reference: upiRef || undefined,
                }
              : undefined,
        };
      }
      if (!animalRequestKey.current) {
        animalRequestKey.current = nextIdempotencyKey();
      }
      const motherResult = await clientRequest<Animal>(
        backendPath("animals"),
        withIdempotencyKey(animalRequestKey.current, {
          method: "POST",
          body: JSON.stringify(payload),
        }),
      );

      let billUploadError: string | null = null;
      if (origin === "PURCHASED" && purchaseBillFile) {
        try {
          const body = new FormData();
          body.append("file", purchaseBillFile);
          await clientRequest(backendPath(`animals/${motherResult.data.id}/purchase/attachments`), {
            method: "POST",
            body,
          });
        } catch (err) {
          billUploadError =
            err instanceof ApiError
              ? err.message
              : "Purchase bill could not be uploaded. Run make docker-migrate and rebuild the API, then upload from Animal 360.";
        }
      }

      let calfResult: Animal | null = null;
      let calfError: string | null = null;

      if (eligibility === "ELIGIBLE" && includeCalf) {
        const calfPayload: Record<string, unknown> = {
          ear_tag: calfEarTag,
          name: calfName,
          species,
          sex: calfSex,
          breed,
          life_stage: "CALF",
          dob: calfDob || undefined,
          origin: calfOrigin,
          arrival_date: arrivalDate,
          dam_id: motherResult.data.id,
          shed_id: calfPenShedId || defaultShedId,
          colour: calfColour,
          marks: calfMarks,
          initial_weight_kg: calfWeight,
          milk_eligibility: "PENDING",
        };
        if (!calfRequestKey.current) {
          calfRequestKey.current = nextIdempotencyKey();
        }
        try {
          const savedCalf = await clientRequest<Animal>(
            backendPath("animals"),
            withIdempotencyKey(calfRequestKey.current, {
              method: "POST",
              body: JSON.stringify(calfPayload),
            }),
          );
          calfResult = savedCalf.data;
          calfRequestKey.current = null;
        } catch (err) {
          calfError = err instanceof ApiError ? err.message : "Calf could not be saved";
        }
      }

      return { mother: motherResult.data, calf: calfResult, calfError, billUploadError };
    },
    onSuccess: async ({ mother, calf, calfError, billUploadError }) => {
      animalRequestKey.current = null;
      const issues = [calfError, billUploadError].filter(Boolean) as string[];
      if (issues.length > 0) {
        setSavedMessage(`Saved ${mother.animal_no}${calf ? ` and calf ${calf.animal_no}` : ""}.`);
        setFormError(issues.join(" "));
      } else {
        setSavedMessage(calf ? `Saved ${mother.animal_no} and calf ${calf.animal_no}.` : `Saved ${mother.animal_no}.`);
        setFormError(null);
      }
      setEarTag("");
      setName("");
      setBreed(defaultBreed);
      setColour(defaultColour);
      setMarks(defaultMarks);
      setWeight(defaultAdultWeightKg);
      setDob(arrivalDate);
      setCalfDob(arrivalDate);
      setSellerName("");
      setSellerVillage("");
      setPrice("");
      setInvoiceNo("");
      setTransportCost("");
      setPurchaseBillFile(null);
      setPaidMethod("CASH");
      if (!calfError) {
        setCalfName("");
        setCalfEarTag("");
        setCalfSex("FEMALE");
        setCalfOrigin("BORN_HERE");
        setCalfDob(arrivalDate);
        setCalfColour(defaultColour);
        setCalfMarks(defaultMarks);
        setCalfWeight(defaultCalfWeightKg);
        setIncludeCalf(true);
      }
      await queryClient.invalidateQueries({ queryKey: ["animals"] });
      await queryClient.invalidateQueries({ queryKey: ["reports"] });
      await queryClient.invalidateQueries({ queryKey: ["animal-history"] });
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
          if (!dob) {
            setFormError("Choose date of birth.");
            return;
          }
          if (origin === "BORN_HERE" && !damId) {
            setFormError("Select the mother buffalo for an animal born here.");
            return;
          }
          if (eligibility === "ELIGIBLE" && includeCalf && !calfDob) {
            setFormError("Choose calf date of birth, or uncheck calf registration.");
            return;
          }
          if (!isPositiveWeight(weight) || (eligibility === "ELIGIBLE" && includeCalf && !isPositiveWeight(calfWeight))) {
            setFormError("Enter a weight in kg, for example 450 or 462.5.");
            return;
          }
          createAnimal.mutate();
        }}
      >
        <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#00786C] p-5">
          <div className="flex items-start gap-3">
            <ColoredIconBadge icon={IdCard} colors={moduleIconColors.animals} size={20} className="h-11 w-11" />
            <div>
              <h3 className="font-serif text-lg text-[#00313C]">Buffalo information</h3>
              <p className="text-sm text-[#63666A]">Start with ear tag and name, then the rest · బర్రె వివరాలు</p>
            </div>
          </div>

          <p className="rounded-xl bg-[#F4F7F8] px-3 py-3 text-sm text-[#00313C]">
            Next number follows species (for example {nextNoHint}).
          </p>

          <div className="grid gap-3 sm:grid-cols-2">
            <FieldLabel label="Ear tag" icon={Tag} tone={fieldTones.indigo}>
              <input
                className={inputClass}
                value={earTag}
                onChange={(event) => setEarTag(event.target.value)}
                placeholder="Farm ear tag"
                autoFocus
              />
            </FieldLabel>
            <FieldLabel label="Name" icon={UserRound} tone={fieldTones.sky}>
              <input
                className={inputClass}
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="Buffalo name"
              />
            </FieldLabel>
          </div>

          <div className="grid gap-3 md:grid-cols-2">
            <FieldLabel label="Species · జాతి" icon={PawPrint} tone={fieldTones.emerald}>
              <select className={inputClass} value={species} onChange={(event) => onSpeciesChange(event.target.value)} aria-label="Species">
                <PicklistOptions list="species" />
              </select>
            </FieldLabel>
            <FieldLabel label="Sex · లింగం" icon={Sparkles} tone={fieldTones.violet}>
              <select className={inputClass} value={sex} onChange={(event) => setSex(event.target.value)} aria-label="Sex">
                <PicklistOptions list="sex" />
              </select>
            </FieldLabel>
            <BreedField
              species={species}
              value={breed}
              onChange={setBreed}
              className="md:col-span-2"
              labelContent={
                <ColoredFieldHeading
                  label={species === "BUFFALO" || !species ? "Barre (బర్రె)" : "Breed (జాతి)"}
                  icon={Layers}
                  tone={fieldTones.cyan}
                />
              }
            />
            <InteractiveDateOfBirthField
              label="Date of birth"
              icon={Cake}
              tone={fieldTones.amber}
              inputClass={inputClass}
              value={dob}
              max={arrivalDate}
              asOfDate={arrivalDate}
              required
              onChange={setDob}
            />
            <FieldLabel label="Origin · ఎలా వచ్చింది" icon={MapPin} tone={fieldTones.rose}>
              <select className={inputClass} value={origin} onChange={(event) => setOrigin(event.target.value)} aria-label="Origin">
                <PicklistOptions list="origin" />
              </select>
            </FieldLabel>
            {origin === "BORN_HERE" ? (
              <FieldLabel label="Mother buffalo" icon={PawPrint} tone={fieldTones.teal}>
                <select
                  className={inputClass}
                  value={damId}
                  onChange={(event) => setDamId(event.target.value)}
                  aria-label="Mother buffalo"
                >
                  <option value="">Select mother</option>
                  {(herd.data?.data ?? [])
                    .filter((item) => item.sex === "FEMALE" && item.life_stage !== "CALF")
                    .map((item) => (
                      <option key={item.id} value={item.id}>
                        {item.animal_no}
                        {item.name ? ` · ${item.name}` : ""}
                      </option>
                    ))}
                </select>
              </FieldLabel>
            ) : null}
            <FieldLabel label="Arrival date" icon={CalendarCheck} tone={fieldTones.blue}>
              <input
                className={inputClass}
                type="date"
                value={arrivalDate}
                onChange={(event) => onArrivalDateChange(event.target.value)}
                required
              />
            </FieldLabel>
            <FieldLabel label="Colour" icon={Palette} tone={fieldTones.fuchsia}>
              <select
                className={inputClass}
                value={colour}
                onChange={(event) => onColourChange(event.target.value)}
                aria-label="Colour"
              >
                <PicklistOptions list="animalColour" />
              </select>
            </FieldLabel>
            <FieldLabel label="Marks" icon={ScanSearch} tone={fieldTones.cyan}>
              <select
                className={inputClass}
                value={marks}
                onChange={(event) => setMarks(event.target.value)}
                aria-label="Marks"
              >
                <PicklistOptions list="animalMarks" />
              </select>
            </FieldLabel>
            <FieldLabel label="Weight (kg)" icon={Scale} tone={fieldTones.orange}>
              <WeightField list="adultWeightKg" value={weight} onChange={setWeight} ariaLabel="Weight" />
            </FieldLabel>
            <FieldLabel label="Milk eligibility · పాల స్థితి" icon={Milk} tone={fieldTones.teal}>
              <select
                className={inputClass}
                value={eligibility}
                onChange={(event) => setEligibility(event.target.value)}
                aria-label="Milk eligibility"
              >
                <option value="PENDING">Non-milking (పాలు ఇవ్వని)</option>
                <option value="ELIGIBLE">Milking (పాలు ఇచ్చే)</option>
              </select>
            </FieldLabel>
          </div>
        </section>

        {eligibility === "ELIGIBLE" ? (
          <section className="surface-card space-y-4 rounded-[1.6rem] border-l-4 border-[#00B2A9] p-5">
            <div className="flex items-start gap-3">
              <ColoredIconBadge icon={Baby} colors={moduleIconColors.animals} size={20} className="h-11 w-11" />
              <div>
                <h3 className="font-serif text-lg text-[#00313C]">Calf details (small buffalo)</h3>
                <p className="text-sm text-[#63666A]">
                  Optional calf linked to this milking mother · దూడ వివరాలు
                </p>
              </div>
            </div>
            <label className="flex items-center gap-2 text-sm text-[#00313C]">
              <input
                type="checkbox"
                checked={includeCalf}
                onChange={(event) => setIncludeCalf(event.target.checked)}
              />
              Register calf (small kid buffalo) with this mother
            </label>
            {includeCalf ? (
              <div className="grid gap-3 md:grid-cols-2">
                <FieldLabel label="Calf name" icon={UserRound} tone={fieldTones.sky}>
                  <input
                    className={inputClass}
                    value={calfName}
                    onChange={(event) => setCalfName(event.target.value)}
                    placeholder="Optional"
                  />
                </FieldLabel>
                <FieldLabel label="Calf ear tag" icon={Tag} tone={fieldTones.indigo}>
                  <input
                    className={inputClass}
                    value={calfEarTag}
                    onChange={(event) => setCalfEarTag(event.target.value)}
                    placeholder="Optional"
                  />
                </FieldLabel>
                <FieldLabel label="Calf sex · లింగం" icon={Sparkles} tone={fieldTones.violet}>
                  <select
                    className={inputClass}
                    value={calfSex}
                    onChange={(event) => setCalfSex(event.target.value)}
                    aria-label="Calf sex"
                  >
                    <PicklistOptions list="sex" />
                  </select>
                </FieldLabel>
                <FieldLabel label="Calf origin · ఎలా వచ్చింది" icon={MapPin} tone={fieldTones.rose}>
                  <select
                    className={inputClass}
                    value={calfOrigin}
                    onChange={(event) => setCalfOrigin(event.target.value)}
                    aria-label="Calf origin"
                  >
                    <option value="BORN_HERE">Born here (ఇక్కడ పుట్టిన)</option>
                    <option value="OPENING_HERD">Already on farm (ఇప్పటికే ఫారంలో)</option>
                  </select>
                </FieldLabel>
                <InteractiveDateOfBirthField
                  label="Calf date of birth"
                  icon={Cake}
                  tone={fieldTones.amber}
                  inputClass={inputClass}
                  value={calfDob}
                  max={arrivalDate}
                  asOfDate={arrivalDate}
                  onChange={setCalfDob}
                />
                <FieldLabel label="Calf colour" icon={Palette} tone={fieldTones.fuchsia}>
                  <select
                    className={inputClass}
                    value={calfColour}
                    onChange={(event) => setCalfColour(event.target.value)}
                    aria-label="Calf colour"
                  >
                    <PicklistOptions list="animalColour" />
                  </select>
                </FieldLabel>
                <FieldLabel label="Calf marks" icon={ScanSearch} tone={fieldTones.cyan}>
                  <select
                    className={inputClass}
                    value={calfMarks}
                    onChange={(event) => setCalfMarks(event.target.value)}
                    aria-label="Calf marks"
                  >
                    <PicklistOptions list="animalMarks" />
                  </select>
                </FieldLabel>
                <FieldLabel label="Calf weight (kg)" icon={Scale} tone={fieldTones.orange}>
                  <WeightField
                    list="calfWeightKg"
                    value={calfWeight}
                    onChange={setCalfWeight}
                    ariaLabel="Calf weight"
                  />
                </FieldLabel>
              </div>
            ) : (
              <p className="text-sm text-[#63666A]">
                Unchecked — only the milking animal will be registered now.
              </p>
            )}
          </section>
        ) : null}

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
              <FieldLabel label="Purchase date" icon={Calendar} tone={fieldTones.blue}>
                <input
                  className={inputClass}
                  type="date"
                  value={purchaseDate}
                  onChange={(event) => setPurchaseDate(event.target.value)}
                  required
                />
              </FieldLabel>
              <FieldLabel label="Seller name" icon={Store} tone={fieldTones.indigo}>
                <input
                  className={inputClass}
                  value={sellerName}
                  onChange={(event) => setSellerName(event.target.value)}
                  required
                />
              </FieldLabel>
              <FieldLabel label="Seller phone number" icon={Phone} tone={fieldTones.teal}>
                <input
                  className={inputClass}
                  type="tel"
                  inputMode="tel"
                  value={sellerPhone}
                  onChange={(event) => setSellerPhone(event.target.value)}
                  placeholder="Optional 10-digit mobile number"
                />
              </FieldLabel>
              <FieldLabel label="Seller address" icon={MapPin} tone={fieldTones.rose}>
                <input className={inputClass} value={sellerVillage} onChange={(event) => setSellerVillage(event.target.value)} />
              </FieldLabel>
              <FieldLabel label="Price (INR)" icon={IndianRupee} tone={fieldTones.emerald}>
                <input className={inputClass} value={price} onChange={(event) => setPrice(event.target.value)} required inputMode="decimal" />
              </FieldLabel>
              <FieldLabel label="Transport cost (INR)" icon={Truck} tone={fieldTones.amber}>
                <input className={inputClass} value={transportCost} onChange={(event) => setTransportCost(event.target.value)} inputMode="decimal" />
              </FieldLabel>
              <FieldLabel label="Total INR paid" icon={Wallet} tone={fieldTones.teal}>
                <input
                  className={`${inputClass} bg-[#F4F7F8] text-[#00313C]`}
                  readOnly
                  aria-readonly="true"
                  value={totalInrPaidLabel || "—"}
                  tabIndex={-1}
                />
                <p className="mt-1 text-xs text-[#63666A]">Auto-filled as price plus transport cost.</p>
              </FieldLabel>
              <FieldLabel label="Payment method" icon={CreditCard} tone={fieldTones.violet}>
                <select
                  className={inputClass}
                  value={paidMethod}
                  onChange={(event) => {
                    const next = event.target.value;
                    setPaidMethod(next);
                    if (next !== "UPI") {
                      setInvoiceNo("");
                    }
                  }}
                  aria-label="Payment method"
                >
                  <PicklistOptions list="paymentMethod" />
                </select>
              </FieldLabel>
              <FieldLabel label="Invoice / UPI reference" icon={FileText} tone={fieldTones.slate}>
                <input
                  className={`${inputClass} ${!isUpiPayment ? "opacity-50" : ""}`}
                  value={invoiceNo}
                  disabled={!isUpiPayment}
                  onChange={(event) => setInvoiceNo(event.target.value)}
                  placeholder={isUpiPayment ? "UPI txn id or invoice no." : "Select UPI payment to enter"}
                />
              </FieldLabel>
              <div className="md:col-span-2">
                <FieldLabel label="Purchase bill (optional)" icon={ImagePlus} tone={fieldTones.cyan}>
                  <span className="text-xs text-[#63666A]">PNG, JPG, PDF, TXT, or DOCX (up to 10 MB)</span>
                  <input
                    className={`${inputClass} mt-1`}
                    type="file"
                    accept={purchaseBillAccept}
                    onChange={(event) => setPurchaseBillFile(event.target.files?.[0] ?? null)}
                  />
                  {purchaseBillFile ? (
                    <span className="mt-1 block text-xs text-[#63666A]">{purchaseBillFile.name}</span>
                  ) : null}
                </FieldLabel>
              </div>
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
            {eligibility === "ELIGIBLE" && includeCalf ? "Save animal & calf" : "Save animal"}
          </ActionButton>
          {formError ? <p className="mt-3 text-sm text-[#9b3d2f]">{formError}</p> : null}
          {savedMessage ? <p className="mt-3 text-sm text-[#00B388]">{savedMessage}</p> : null}
        </div>
      </form>
    </div>
  );
}
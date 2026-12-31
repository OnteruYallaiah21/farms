/** Bilingual picklist labels — API values stay English; UI shows English (Telugu). */

export type PicklistItem = {
  value: string;
  en: string;
  te: string;
};

export type PicklistId =
  | "species"
  | "sex"
  | "lifeStage"
  | "origin"
  | "milkEligibility"
  | "expenseCategory"
  | "financeCategory"
  | "paymentMethod"
  | "session"
  | "feedIntake"
  | "waterIntake"
  | "behaviour"
  | "herdReportKind"
  | "animalStatus"
  | "recordStatus"
  | "userRole"
  | "assignableUserRole"
  | "feedType"
  | "customerKind"
  | "farmStatus"
  | "buffaloBreed"
  | "healthRestrictionKind"
  | "animalColour"
  | "animalMarks"
  | "adultWeightKg"
  | "calfWeightKg";

function item(value: string, en: string, te: string): PicklistItem {
  return { value, en, te };
}

function kgItems(values: number[]): PicklistItem[] {
  return values.map((kg) => item(String(kg), `${kg} kg`, `${kg} కిలోలు`));
}

function rangeKg(start: number, end: number, step: number): number[] {
  const values: number[] = [];
  for (let kg = start; kg <= end; kg += step) {
    values.push(kg);
  }
  return values;
}

export const picklists: Record<PicklistId, readonly PicklistItem[]> = {
  species: [
    item("BUFFALO", "Buffalo", "బర్రె"),
    item("CATTLE", "Cattle", "ఆవు"),
  ],
  sex: [
    item("FEMALE", "Female", "ఆడ"),
    item("MALE", "Male", "మగ"),
  ],
  lifeStage: [
    item("CALF", "Calf", "చిన్న దూడ"),
    item("GROWING", "Growing", "పెరుగుతున్న దూడ"),
    item("ADULT", "Adult", "పూర్తి వయసు"),
  ],
  origin: [
    item("PURCHASED", "Purchased", "కొనుగోలు"),
    item("BORN_HERE", "Born here", "ఇక్కడ పుట్టిన"),
  ],
  milkEligibility: [
    item("PENDING", "Non-milking", "పాలు ఇవ్వని"),
    item("ELIGIBLE", "Milking", "పాలు ఇచ్చే"),
    item("HELD", "Milk held", "పాల నిలుపుదల"),
  ],
  expenseCategory: [
    item("FEED", "Feed", "దాణా"),
    item("MEDICAL", "Medical", "వైద్యం"),
    item("SUPPLY", "Supply", "సామగ్రి"),
    item("MAINTENANCE", "Maintenance", "నిర్వహణ"),
    item("OTHER", "Other", "ఇతర"),
  ],
  financeCategory: [
    item("FEED", "Feed", "దాణా"),
    item("MEDICAL", "Medical", "వైద్యం"),
    item("SUPPLY", "Supply", "సామగ్రి"),
    item("SALARY", "Salary", "జీతం"),
    item("SALE", "Sale", "అమ్మకం"),
    item("PAYMENT", "Payment", "చెల్లింపు"),
    item("MAINTENANCE", "Maintenance", "నిర్వహణ"),
    item("VET", "Vet", "పశు వైద్యం"),
    item("LABOUR", "Labour", "కూలీ"),
    item("TRANSPORT", "Transport", "రవాణా"),
    item("UTILITIES", "Utilities", "విద్యుత్ / నీరు"),
    item("OTHER", "Other", "ఇతర"),
  ],
  paymentMethod: [
    item("CASH", "Cash", "నగదు"),
    item("UPI", "UPI", "యూపీఐ"),
    item("BANK", "Bank", "బ్యాంక్"),
  ],
  session: [
    item("MORNING", "Morning", "ఉదయం"),
    item("MIDDAY", "Mid-day", "మధ్యాహ్నం"),
    item("LUNCH", "Lunch", "భోజనం"),
    item("OTHER", "Other", "ఇతర"),
    item("EVENING", "Evening", "సాయంత్రం"),
  ],
  feedIntake: [
    item("NORMAL", "Normal", "సాధారణం"),
    item("LESS_THAN_USUAL", "Less than usual", "సాధారణం కంటే తక్కువ"),
    item("NOT_EATING", "Not eating", "తినడం లేదు"),
    item("NOT_OBSERVED", "Not observed", "గమనించలేదు"),
  ],
  waterIntake: [
    item("NORMAL", "Normal", "సాధారణం"),
    item("LESS_THAN_USUAL", "Less than usual", "సాధారణం కంటే తక్కువ"),
    item("EXCESSIVE", "Excessive", "ఎక్కువ"),
    item("NOT_OBSERVED", "Not observed", "గమనించలేదు"),
  ],
  behaviour: [
    item("NORMAL", "Normal", "సాధారణం"),
    item("UNUSUAL", "Unusual", "అసాధారణం"),
    item("WEAK", "Weak", "బలహీనం"),
    item("RESTLESS", "Restless", "అశాంతం"),
    item("OTHER", "Other", "ఇతర"),
  ],
  herdReportKind: [
    item("INCIDENT", "Health issue", "ఆరోగ్య సమస్య"),
    item("BIRTH", "Birth", "జననం"),
    item("DEATH", "Death", "మరణం"),
  ],
  animalStatus: [
    item("ACTIVE", "Active", "సక్రియం"),
    item("DEAD", "Dead", "మరణించిన"),
    item("EXITED", "Exited", "ఫారం వదిలిన"),
    item("DRAFT", "Draft", "ప్రారంభ డ్రాఫ్ట్"),
    item("REPORTED", "Reported", "నమోదు చేసిన"),
  ],
  recordStatus: [
    item("STARTED", "Started", "ప్రారంభించిన"),
    item("SUBMITTED", "Submitted", "సమర్పించిన"),
    item("PENDING", "Pending", "పెండింగ్"),
    item("APPROVED", "Approved", "ఆమోదించిన"),
    item("REJECTED", "Rejected", "తిరస్కరించిన"),
    item("RETURNED", "Returned", "తిరిగి పంపిన"),
    item("DRAFT", "Draft", "డ్రాఫ్ట్"),
  ],
  userRole: [
    item("ADMIN", "Admin", "నిర్వాహకుడు"),
    item("OPERATOR", "Supervisor", "సూపర్‌వైజర్"),
    item("WORKER", "Supervisor", "సూపర్‌వైజర్"),
  ],
  assignableUserRole: [
    item("ADMIN", "Admin", "నిర్వాహకుడు"),
    item("OPERATOR", "Supervisor", "సూపర్‌వైజర్"),
  ],
  feedType: [
    item("DRY_FODDER", "Dry fodder", "ఎండు మేత"),
    item("GREEN_FODDER", "Green fodder", "పచ్చి మేత"),
    item("CONCENTRATE", "Concentrate", "మిశ్రమ దాణా"),
    item("MINERAL_MIX", "Mineral mix", "మినరల్ మిశ్రమం"),
    item("OTHER", "Other feed", "ఇతర దాణా"),
  ],
  customerKind: [
    item("HOUSEHOLD", "Household", "గృహ వినియోగం"),
    item("DAIRY", "Dairy", "పాల షాపు / డైరీ"),
    item("COLLECTION_CENTRE", "Collection centre", "సేకరణ కేంద్రం"),
    item("OTHER", "Other customer", "ఇతర కొనుగోలుదారు"),
  ],
  farmStatus: [
    item("ACTIVE", "Active", "సక్రియం"),
    item("INACTIVE", "Inactive", "నిష్క్రియం"),
  ],
  healthRestrictionKind: [
    item("MILK", "Milk hold", "పాల నిలుపుదల"),
    item("MOVEMENT", "Movement hold", "కదలిక నిలుపుదల"),
    item("GENERAL", "General care", "సాధారణ సంరక్షణ"),
  ],
  buffaloBreed: [
    item("Murrah", "Murrah", "ముర్రా బర్రె"),
    item("Natu / Desi", "Natu / Desi", "నాటు గేదె"),
    item("Jaffarabadi", "Jaffarabadi", "జాఫ్రాబాదీ బర్రె"),
    item("Mehsana", "Mehsana", "మెహసానా బర్రె"),
  ],
  animalColour: [
    item("Black", "Black", "నలుపు"),
    item("Grey", "Grey", "బూడిద"),
    item("Brown", "Brown", "గోధుమ"),
    item("White", "White", "తెలుపు"),
    item("Mixed", "Mixed", "మిశ్రమం"),
  ],
  animalMarks: [
    item("None", "None", "ఏమీ లేవు"),
    item("White forehead", "White forehead", "నుదుట తెలుపు"),
    item("White legs", "White legs", "కాళ్లపై తెలుపు"),
    item("White tail", "White tail", "తోకపై తెలుపు"),
    item("Horn marks", "Horn marks", "కొమ్ము గుర్తులు"),
    item("Other", "Other", "ఇతర"),
  ],
  adultWeightKg: kgItems(rangeKg(100, 700, 1)),
  calfWeightKg: kgItems(rangeKg(20, 80, 5)),
};

const byValue = new Map<string, PicklistItem>();

for (const list of Object.values(picklists)) {
  for (const entry of list) {
    byValue.set(entry.value, entry);
  }
}

export function picklistChoiceLabel(entry: PicklistItem): string {
  return `${entry.en} (${entry.te})`;
}

export function picklistDisplayByValue(value: string | null | undefined): string | null {
  if (!value) {
    return null;
  }
  const entry = byValue.get(value) ?? byValue.get(value.toUpperCase());
  if (!entry) {
    return null;
  }
  return picklistChoiceLabel(entry);
}

/** Prefer this when the same API code exists in multiple picklists (e.g. OTHER). */
export function picklistDisplayByPicklist(
  id: PicklistId,
  value: string | null | undefined,
): string | null {
  if (!value) {
    return null;
  }
  const entry = picklists[id].find((item) => item.value === value || item.value === value.toUpperCase());
  if (!entry) {
    return null;
  }
  return picklistChoiceLabel(entry);
}

export function picklistItems(id: PicklistId): readonly PicklistItem[] {
  return picklists[id];
}
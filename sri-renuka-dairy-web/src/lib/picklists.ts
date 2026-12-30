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
  | "healthRestrictionKind";

function item(value: string, en: string, te: string): PicklistItem {
  return { value, en, te };
}

export const picklists: Record<PicklistId, readonly PicklistItem[]> = {
  species: [
    item("BUFFALO", "Buffalo", "బర్రు"),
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
    item("PENDING", "Milk pending", "పాలు ఇంకా నిర్ణయించలేదు"),
    item("ELIGIBLE", "Milk eligible", "పాలు ఇవ్వదగిన"),
    item("HELD", "Milk held", "పాలు నిలుపుదల"),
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
    item("UTILITIES", "Utilities", "వಿದ్యుత్ / నీరు"),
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
    item("LESS_THAN_USUAL", "Less than usual", "సాధారణ కంటే తక్కువ"),
    item("NOT_EATING", "Not eating", "తినడం లేదు"),
    item("NOT_OBSERVED", "Not observed", "గమనించలేదు"),
  ],
  waterIntake: [
    item("NORMAL", "Normal", "సాధారణం"),
    item("LESS_THAN_USUAL", "Less than usual", "సాధారణ కంటే తక్కువ"),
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
    item("BIRTH", "Birth", "పుట్టిన"),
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
    item("DRY_FODDER", "Dry fodder", "ఎండిన పచ్చి"),
    item("GREEN_FODDER", "Green fodder", "పచ్చి పచ్చిక"),
    item("CONCENTRATE", "Concentrate", "మిశ్రమ దాణా"),
    item("MINERAL_MIX", "Mineral mix", "మినరల్ మిశ్రమం"),
    item("OTHER", "Other feed", "ఇతర దాణా"),
  ],
  customerKind: [
    item("HOUSEHOLD", "Household", "గృహ వినియోగం"),
    item("DAIRY", "Dairy", "పాల షాపు / డైరీ"),
    item("COLLECTION_CENTRE", "Collection centre", "సేకరణ కేంద్రం"),
    item("OTHER", "Other buyer", "ఇతర కొనుగోలుదారు"),
  ],
  farmStatus: [
    item("ACTIVE", "Active", "సక్రియం"),
    item("INACTIVE", "Inactive", "నిష్క్రియం"),
  ],
  healthRestrictionKind: [
    item("MILK", "Milk hold", "పాలు నిలుపుదల"),
    item("MOVEMENT", "Movement hold", "కదలిక నిలుపుదల"),
    item("GENERAL", "General care", "సాధారణ సంరక్షణ"),
  ],
  buffaloBreed: [
    item("Murrah", "Murrah", "ముర్రా బర్రు"),
    item("Natu / Desi", "Natu / Desi", "నాటు గేదె · చిన్న దూడ"),
    item("Jaffarabadi", "Jaffarabadi", "జాఫ్రాబాదీ బర్రు"),
    item("Mehsana", "Mehsana", "మెహసానా బర్రు"),
  ],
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
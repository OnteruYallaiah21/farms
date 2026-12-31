export type RoleName = "ADMIN" | "OPERATOR" | "WORKER";

export type Actor = {
  id: string;
  display_name: string;
  username: string;
  role: string;
};
export type UserStatus = "ACTIVE" | "DISABLED";
export type FarmStatus = "ACTIVE" | "INACTIVE";

export type Pagination = {
  page: number;
  page_size: number;
  total_records: number;
  total_pages: number;
};

export type ApiErrorDetail = {
  field?: string;
  message: string;
};

export type ApiErrorBody = {
  success: false;
  error: {
    code: string;
    message: string;
    details?: ApiErrorDetail[];
  };
  request_id: string;
};

export type ApiSuccess<T> = {
  success: true;
  message?: string;
  data: T;
  pagination?: Pagination;
  request_id: string;
};

export type User = {
  id: string;
  farm_id: string;
  username: string;
  email: string;
  display_name: string;
  phone?: string | null;
  status: UserStatus;
  role: RoleName;
  must_change_password: boolean;
  created_at: string;
  updated_at?: string | null;
  version: number;
};

export type Farm = {
  id: string;
  name: string;
  code: string;
  timezone: string;
  status: FarmStatus;
  created_at: string;
  updated_at?: string | null;
  version: number;
};

export type Role = {
  id: string;
  name: RoleName;
  description: string;
};

export type Permission = {
  id: string;
  code: string;
  description: string;
};

export type AuditLog = {
  id: string;
  farm_id?: string | null;
  user_id?: string | null;
  module: string;
  action: string;
  resource_type: string;
  resource_id?: string | null;
  previous_values?: unknown;
  updated_values?: unknown;
  reason?: string | null;
  request_id?: string | null;
  created_at: string;
};

export type TokenPair = {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
  user: User;
};

export type Shed = {
  id: string;
  name: string;
  kind: string;
  status: string;
};

export type Animal = {
  id: string;
  animal_no: string;
  ear_tag?: string | null;
  name?: string | null;
  species: string;
  sex: string;
  breed?: string | null;
  life_stage: string;
  dob?: string | null;
  age_years?: number | null;
  age_months?: number | null;
  origin: string;
  arrival_date: string;
  dam_id?: string | null;
  shed_id: string;
  shed_name: string;
  colour?: string | null;
  marks?: string | null;
  initial_weight_kg?: string | null;
  milk_eligibility: string;
  status: string;
  created_by?: Actor | null;
  created_at?: string;
  version: number;
};

export type AnimalPurchase = {
  id: string;
  animal_id: string;
  seller_name: string;
  seller_phone?: string | null;
  seller_village?: string | null;
  purchase_date: string;
  price_inr: string;
  invoice_no?: string | null;
  extra_costs: { type: string; payee?: string | null; amount_inr: string }[];
  payments: {
    id: string;
    payee?: string | null;
    amount_inr: string;
    method: string;
    reference?: string | null;
    paid_at: string;
  }[];
  attachments?: { id: string; name: string; media_type: string; size_bytes: number }[];
};

export type FinancialEntry = {
  id: string;
  entry_date: string;
  category: string;
  description: string;
  amount_inr: string;
  method: string;
  reference?: string | null;
  payee?: string | null;
  notes?: string | null;
  created_by?: Actor | null;
  created_at: string;
  version: number;
};

export type BillAttachment = {
  id: string;
  name: string;
  media_type: string;
  size: number;
};

export type OperatingBill = {
  id: string;
  vendor_name: string;
  vendor_phone?: string | null;
  bill_date: string;
  invoice_no?: string | null;
  category: string;
  description: string;
  total_inr: string;
  paid_inr: string;
  method?: string | null;
  receipt_ref?: string | null;
  notes?: string | null;
  status: string;
  submitted_by?: Actor | null;
  submitted_at?: string | null;
  created_by?: Actor | null;
  created_at: string;
  version: number;
  decision?: {
    outcome: string;
    comment: string;
    decided_by?: Actor | null;
    created_at: string;
  } | null;
  attachments?: BillAttachment[];
};

export type ProposedAnimalDetails = {
  animal_no: string;
  ear_tag?: string;
  name?: string;
  species: string;
  sex: string;
  breed?: string;
  life_stage: string;
  dob?: string;
  age_years?: number | null;
  age_months?: number | null;
  arrival_date: string;
  shed_id: string;
  colour?: string;
  marks?: string;
  initial_weight_kg?: string;
  milk_eligibility: string;
};

export type AnimalChangeRequest = {
  id: string;
  animal_id: string;
  animal_no: string;
  kind: string;
  reason: string;
  current_snapshot: Animal;
  proposed_value: ProposedAnimalDetails;
  status: string;
  requested_by?: Actor | null;
  decided_by?: Actor | null;
  decision_comment?: string | null;
  decided_at?: string | null;
  created_at: string;
  version: number;
};

export type MilkEntry = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  species: string;
  farm_date: string;
  session: string;
  quantity_litres?: string;
  fat_percent?: string;
  temperature_c?: string;
  feed_name?: string;
  feed_qty_kg?: string;
  status: string;
  started_by?: Actor | null;
  milking_started_at: string;
  collected_at?: string | null;
  submitted_by?: Actor | null;
  submitted_at?: string | null;
  created_at: string;
  version: number;
};

export type HerdReport = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  calf_id?: string | null;
  calf_no?: string | null;
  calf_name?: string | null;
  kind: string;
  notes: string;
  temperature_c?: string | null;
  farm_date: string;
  image_content_type: string;
  image_size_bytes: number;
  reported_by?: Actor | null;
  reported_at: string;
  created_at: string;
  version: number;
};

export type MilkCustomer = {
  id: string;
  name: string;
  phone?: string | null;
  customer_kind: string;
  notes?: string | null;
  created_at: string;
  version: number;
};

export type MilkSale = {
  id: string;
  customer_id: string;
  customer_name: string;
  customer_phone?: string | null;
  customer_kind: string;
  farm_date: string;
  quantity_litres: string;
  rate_per_litre_inr: string;
  total_inr: string;
  payment_method: string;
  notes?: string | null;
  recorded_by?: Actor | null;
  recorded_at: string;
  created_at: string;
  version: number;
};

export type FeedEntry = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  species: string;
  farm_date: string;
  session: string;
  feed_type: string;
  feed_name: string;
  quantity_kg: string;
  leftover_kg?: string | null;
  notes?: string | null;
  status: string;
  submitted_by?: Actor | null;
  fed_at: string;
  submitted_at: string;
  created_at: string;
  version: number;
};

export type ReportMonthAnalytics = {
  month: string;
  month_start: string;
  month_end: string;
  milk_litres: string;
  milk_entries: number;
  sales_inr: string;
  expenses_inr: string;
};

export type MilkYieldBucket = {
  label: string;
  date?: string;
  litres: string;
  entries: number;
};

export type ChartVisualsResponse = {
  engine: string;
  charts: Record<string, string>;
  error?: string;
};

export type MilkYieldReport = {
  period: string;
  anchor_date: string;
  range_start: string;
  range_end: string;
  total_litres: string;
  total_entries: number;
  buckets: MilkYieldBucket[];
};

export type FeedYieldBucket = {
  label: string;
  date?: string;
  kilograms: string;
  entries: number;
};

export type FeedYieldReport = {
  period: string;
  anchor_date: string;
  range_start: string;
  range_end: string;
  total_kg: string;
  total_entries: number;
  buckets: FeedYieldBucket[];
};

export type ReportDayMilk = {
  date: string;
  litres: string;
  entries: number;
};

export type ReportAnalytics = {
  farm_date: string;
  range_start: string;
  range_end: string;
  months: ReportMonthAnalytics[];
  daily_milk: ReportDayMilk[];
  expense_by_category: Record<string, string>;
  bills_by_status: Record<string, number>;
  financial_by_category: Record<string, string>;
};

export type ReportOverview = {
  animals_total: number;
  active_animals: number;
  draft_animals: number;
  female_animals: number;
  male_animals: number;
  buffalo_animals: number;
  cattle_animals: number;
  milking_animals: number;
  non_milking_animals: number;
  calf_animals: number;
  growing_animals: number;
  adult_animals: number;
  arrived_today: number;
  milk_today_litres: string;
  milk_today_entries: number;
  farm_date: string;
  recent_arrivals: AnimalArrival[];
  by_origin: Record<string, number>;
  by_life_stage: Record<string, number>;
  by_species: Record<string, number>;
  purchase_count?: number;
  purchase_total_inr?: string;
  paid_total_inr?: string;
  unpaid_total_inr?: string;
};

export type AnimalArrival = {
  id: string;
  animal_no: string;
  name?: string | null;
  species: string;
  sex: string;
  arrival_date: string;
  status: string;
  milk_eligibility: string;
};

export type HistoryRelatedAnimal = {
  id: string;
  animal_no: string;
  name?: string | null;
};

export type AnimalHistoryEvent = {
  kind: string;
  title: string;
  detail: string;
  farm_date?: string | null;
  occurred_at: string;
  actor?: Actor | null;
  related_animal?: HistoryRelatedAnimal | null;
};

export type AnimalHistorySummary = {
  birth_reports: number;
  death_reports: number;
  incident_reports: number;
  milk_records: number;
  feed_records: number;
};

export type AnimalHistory = {
  animal: Animal;
  summary: AnimalHistorySummary;
  events: AnimalHistoryEvent[];
};

export type HealthHold = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  restriction_kind: string;
  reason: string;
  status: string;
  started_at: string;
  released_at?: string | null;
  release_evidence?: string | null;
  created_by_name: string;
  released_by_name?: string | null;
  created_at: string;
  version: number;
};

export type Treatment = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  medicine: string;
  dose: string;
  unit: string;
  administered_at: string;
  withdrawal_until?: string | null;
  notes?: string | null;
  recorded_by_name: string;
  created_at: string;
  version: number;
};

export type DailyActivityEntry = {
  id: string;
  animal_id: string;
  animal_no: string;
  animal_name?: string | null;
  farm_date: string;
  session: string;
  milk_quantity_litres?: string | null;
  fat_percent?: string | null;
  temperature_c?: string | null;
  weight_kg?: string | null;
  feed_intake: string;
  water_intake: string;
  behaviour: string;
  abnormal_observed: boolean;
  abnormal_notes?: string | null;
  remarks?: string | null;
  status: string;
  recorded_at: string;
  created_at: string;
  version: number;
};

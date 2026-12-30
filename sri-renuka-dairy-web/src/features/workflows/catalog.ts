export type RoleKey = "ADMIN" | "OPERATOR" | "WORKER" | "SYSTEM";

export type RoleFilter = "ALL" | "ADMIN" | "OPERATOR" | "WORKER";

export type FormItem = {
  action: string;
  enters: string;
  after: string;
};

export type WorkflowStep = {
  role: RoleKey;
  action: string;
};

export type Workflow = {
  id: string;
  title: string;
  roles: Exclude<RoleKey, "SYSTEM">[];
  steps: WorkflowStep[];
  exception: string;
  record: string;
};

export const roleSummaries = {
  ADMIN: {
    title: "Admin",
    duty: "Register, decide, and audit",
    summary:
      "Buy and register animals, keep private purchase prices, review operating bills with a written decision, manage access, and review exceptions and partner accounts.",
  },
  OPERATOR: {
    title: "Operator",
    duty: "Run the shift",
    summary:
      "Open the shift, assign work, record daily care, verify Worker entries, submit operating bills, record sales and payments, and prepare the day close.",
  },
  WORKER: {
    title: "Worker",
    duty: "Complete assigned tasks",
    summary:
      "Report milk, feed, water, health, cleaning, and supply needs for assigned animals and tasks. Workers see assigned animals and their own task status only.",
  },
} as const;

export const roleForms: Record<Exclude<RoleFilter, "ALL">, FormItem[]> = {
  ADMIN: [
    {
      action: "Add animal",
      enters: "Number, species, breed, age or birth date, sex, origin, shed, and status.",
      after: "Admin can edit with a reason. Operator can only request a change.",
    },
    {
      action: "Record animal purchase",
      enters: "Seller, date, price, extra costs, private proof, payments, and references.",
      after: "Admin only. Posted money changes use a linked adjustment.",
    },
    {
      action: "Review operating bill",
      enters: "Inspect the receipt, choose approve, return, or reject, and type a required comment.",
      after: "The decision is permanent. A returned version goes back to the Operator.",
    },
    {
      action: "Verify Operator shift",
      enters: "Select entries, compare counts, accept, or enter a return reason.",
      after: "Locked after verification. Individual exceptions return to the Operator.",
    },
    {
      action: "Decide correction",
      enters: "Compare original and proposed value, inspect evidence, choose a decision, and add a reason.",
      after: "On approval, a new revision is posted. The original is not overwritten.",
    },
    {
      action: "Partner entry",
      enters: "Partner, contribution or loan, amount, date, mode, and proof.",
      after: "Another Admin verifies. Corrections use a linked adjustment.",
    },
    {
      action: "Manage access",
      enters: "Name, login, role, farm, and active status.",
      after: "Admin can suspend access and record the reason for role changes.",
    },
  ],
  OPERATOR: [
    {
      action: "Open shift and assign",
      enters: "Date, shift, shed, workers, animal group, duties, and due time.",
      after: "Unfinished work can be reassigned with a reason. Completed tasks stay with the original author.",
    },
    {
      action: "Enter daily care",
      enters: "Milk, feed, water, health, weight, cleaning, or calf fields.",
      after: "Only draft or returned entries can be edited. Another Operator or Admin verifies.",
    },
    {
      action: "Review Worker entry",
      enters: "Select verified entries or return an individual task with a comment.",
      after: "Worker values are not rewritten. After verification, request an adjustment.",
    },
    {
      action: "Report birth or animal change",
      enters: "Tag or dam, event type, actual time, requested change, reason, and photo if needed.",
      after: "Admin updates the master record. Operator can revise only returned requests.",
    },
    {
      action: "Log treatment or release evidence",
      enters: "Case, instructions, medicine, time, next check, and veterinary proof.",
      after: "A hold applies immediately. Safety holds are not removed by editing a draft.",
    },
    {
      action: "Record stock",
      enters: "Item, lot, received or issued quantity, unit, count, expiry, and discrepancy reason.",
      after: "Stock adjustments need Admin review. Posted errors are reversed, not overwritten.",
    },
    {
      action: "Operating purchase",
      enters: "Vendor, date, bill number, category, lines, amount paid, method, receipt, and notes.",
      after: "Operator edits only a draft or returned version. Admin must comment.",
    },
    {
      action: "Milk sale and collection",
      enters: "Buyer, batch, accepted quantity, rate, deduction, amount received, and payment reference.",
      after: "A posted sale or receipt is locked. Request a correction to change it.",
    },
    {
      action: "Close shift",
      enters: "Actual stock, cash, UPI references, pending tasks, and explanations.",
      after: "Unresolved drafts must be fixed before close. The day locks after confirmed close.",
    },
    {
      action: "Request correction",
      enters: "Record ID, proposed value, reason, evidence, and affected date.",
      after: "No change until Admin approves. The decision comment comes back to the requester.",
    },
  ],
  WORKER: [
    {
      action: "Record milk or test",
      enters: "Assigned tag, time, litres or kg, appearance, sample, and test values if taken.",
      after: "Only a draft or returned entry can be changed. Operator verifies.",
    },
    {
      action: "Record feed or water",
      enters: "Group or tag, variety, offered, leftover, and waste kg, or water readings in litres.",
      after: "Operator checks. Shared readings stay group records.",
    },
    {
      action: "Health, weight, or birth",
      enters: "Animal or dam, time, reading, unit, symptoms, action, and evidence.",
      after: "Urgent issues are reported immediately. Workers do not create animals or approve treatment.",
    },
    {
      action: "Cleaning or repair report",
      enters: "Task, completion time, problem, severity, and optional photo.",
      after: "Operator checks or returns. Workers have no purchase or payment authority.",
    },
    {
      action: "Report supply need",
      enters: "Item, quantity, unit, need-by date, and reason.",
      after: "Operator handles the purchase and receipt. No cost fields are shown.",
    },
    {
      action: "Ask for correction",
      enters: "Own record, reason, corrected quantity, and supporting note.",
      after: "Pending records can be returned. Verified changes need Admin approval.",
    },
  ],
};

export const workflows: Workflow[] = [
  {
    id: "F02",
    title: "Partner contribution or loan",
    roles: ["ADMIN"],
    steps: [
      { role: "ADMIN", action: "Enter partner, type, and amount" },
      { role: "ADMIN", action: "Another partner checks proof" },
      { role: "SYSTEM", action: "Post to the correct ledger" },
      { role: "ADMIN", action: "Review running balances" },
    ],
    exception: "A missing reference stays pending. A loan is not equity.",
    record: "Partner, transfer reference, date, and signed terms.",
  },
  {
    id: "F03",
    title: "Register a purchased animal",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "ADMIN", action: "Enter animal number and age" },
      { role: "ADMIN", action: "Enter private price and proof" },
      { role: "ADMIN", action: "Confirm profile and save" },
      { role: "SYSTEM", action: "Publish safe fields only" },
      { role: "OPERATOR", action: "Select tag for the shift" },
    ],
    exception: "Duplicate tag or missing purchase details stay in draft.",
    record: "Animal ID linked to a private purchase ID.",
  },
  {
    id: "F04",
    title: "Correct animal details",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "OPERATOR", action: "Report a mismatch on the tag" },
      { role: "ADMIN", action: "Check original evidence" },
      { role: "ADMIN", action: "Edit profile with a reason" },
      { role: "SYSTEM", action: "Keep version and history" },
    ],
    exception: "Only Admin can correct the master record or purchase amount.",
    record: "Before, after, actor, time, and reason.",
  },
  {
    id: "F05",
    title: "New arrival and shed assignment",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "OPERATOR", action: "Place animal in isolation" },
      { role: "WORKER", action: "Log assigned checks" },
      { role: "OPERATOR", action: "Attach veterinary clearance" },
      { role: "SYSTEM", action: "Update shed and eligible tasks" },
    ],
    exception: "Without clearance, keep isolation and separate milk handling.",
    record: "Movement history and effective dates.",
  },
  {
    id: "F06",
    title: "Assign the daily shift",
    roles: ["ADMIN", "OPERATOR", "WORKER"],
    steps: [
      { role: "OPERATOR", action: "Select shift and team" },
      { role: "SYSTEM", action: "List due animals and tasks" },
      { role: "WORKER", action: "Open assigned checklist" },
      { role: "OPERATOR", action: "Review missing work" },
      { role: "ADMIN", action: "Review exceptions only" },
    ],
    exception: "Reassign absence or record a skipped task and reason.",
    record: "One assignment per task, date, animal or pen, and shift.",
  },
  {
    id: "F07",
    title: "Temperature, weight, and health",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Enter observation and time" },
      { role: "SYSTEM", action: "Flag abnormal or missing reading" },
      { role: "OPERATOR", action: "Inspect and contact the vet as needed" },
      { role: "OPERATOR", action: "Schedule next check" },
    ],
    exception: "Urgent concerns trigger immediate contact even if offline.",
    record: "Value, unit, method, symptoms, and follow-up.",
  },
  {
    id: "F08",
    title: "Treatment and restricted milk",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Report concern and segregate milk" },
      { role: "OPERATOR", action: "Apply hold and record vet advice" },
      { role: "WORKER", action: "Log authorized care" },
      { role: "OPERATOR", action: "Verify withdrawal and clearance" },
      { role: "SYSTEM", action: "Release future eligible milk" },
    ],
    exception: "Unknown status stays on hold. Quarantine mixed batches and review earlier dispatches.",
    record: "Prescription, dose log, last administration, hold window, and clearance proof.",
  },
  {
    id: "F09",
    title: "Feed, grass, and water",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "OPERATOR", action: "Issue feed by lot to the pen" },
      { role: "WORKER", action: "Weigh offered and leftover feed" },
      { role: "WORKER", action: "Log water and losses" },
      { role: "OPERATOR", action: "Verify totals" },
      { role: "SYSTEM", action: "Update usage and cost" },
    ],
    exception: "Never invent individual intake from a shared trough.",
    record: "Feed variety, lot, kg, water litres, scope, and method.",
  },
  {
    id: "F10",
    title: "Milk each animal",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Select animal and session" },
      { role: "WORKER", action: "Enter time and quantity" },
      { role: "OPERATOR", action: "Verify or return" },
      { role: "SYSTEM", action: "Route to available or held milk" },
    ],
    exception: "Zero needs a reason. Duplicate submissions are rejected and missing sessions are flagged.",
    record: "Animal, time, event ID, quantity, unit, and operator.",
  },
  {
    id: "F11",
    title: "Test quality and pool milk",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "OPERATOR", action: "Identify eligible collections" },
      { role: "OPERATOR", action: "Create batch and sample" },
      { role: "WORKER", action: "Record assigned test results" },
      { role: "OPERATOR", action: "Verify and release batch" },
    ],
    exception: "Hold failed or uncertain batches. Untested is not zero.",
    record: "Sample scope, fat %, SNF %, result, and linked contributions.",
  },
  {
    id: "F12",
    title: "Breeding and pregnancy follow-up",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Record heat observation" },
      { role: "OPERATOR", action: "Log service and technician" },
      { role: "OPERATOR", action: "Record confirmed result" },
      { role: "SYSTEM", action: "Schedule next check" },
    ],
    exception: "Unconfirmed status stays unknown. Record unsuccessful attempts.",
    record: "Animal, date, method, cost, and confirmed due dates.",
  },
  {
    id: "F13",
    title: "Register a birth",
    roles: ["ADMIN", "OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Report mother and birth time" },
      { role: "OPERATOR", action: "Log birth and temporary ID" },
      { role: "ADMIN", action: "Register each calf" },
      { role: "SYSTEM", action: "Link prior care to the permanent ID" },
    ],
    exception: "Never count a temporary ID as a second calf.",
    record: "Parent link, birth event, and calf ID.",
  },
  {
    id: "F14",
    title: "Animal transfer, sale, or death",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "OPERATOR", action: "Report event and evidence" },
      { role: "SYSTEM", action: "Suspend tasks if necessary" },
      { role: "ADMIN", action: "Confirm master change" },
      { role: "SYSTEM", action: "Retain full history" },
    ],
    exception: "Never wait for approval to report an urgent incident.",
    record: "Date, reason, evidence, and status.",
  },
  {
    id: "F15",
    title: "Buy supplies or services",
    roles: ["ADMIN", "OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Report need if applicable" },
      { role: "OPERATOR", action: "Enter bill and costs" },
      { role: "OPERATOR", action: "Attach receipt and submit" },
      { role: "ADMIN", action: "Review and comment" },
      { role: "SYSTEM", action: "Post approved bill once" },
    ],
    exception: "No receipt or an empty Admin comment blocks submission or decision.",
    record: "Bill, lines, receipt, and decision.",
  },
  {
    id: "F16",
    title: "Fix a returned bill",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "ADMIN", action: "Return with a reason" },
      { role: "OPERATOR", action: "Replace proof or correct lines" },
      { role: "OPERATOR", action: "Resubmit a new revision" },
      { role: "ADMIN", action: "Review again with a comment" },
    ],
    exception: "Rejected bills remain closed.",
    record: "Both versions, receipt links, and comments.",
  },
  {
    id: "F17",
    title: "Settle an operating bill",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "OPERATOR", action: "Record paid amount or credit" },
      { role: "ADMIN", action: "Check proof and approve bill" },
      { role: "OPERATOR", action: "Confirm any later payment" },
      { role: "SYSTEM", action: "Update supplier or staff due" },
    ],
    exception: "A paid bill is never paid again on approval.",
    record: "Payee, payer, reference, date, and balance.",
  },
  {
    id: "F18",
    title: "Stock count, loss, or expiry",
    roles: ["ADMIN", "OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Report damage or waste" },
      { role: "OPERATOR", action: "Count stock and isolate items" },
      { role: "ADMIN", action: "Review write-off" },
      { role: "SYSTEM", action: "Post adjustment" },
    ],
    exception: "Unapproved losses stay visible as unresolved differences.",
    record: "Item, lot, expected versus counted quantity, and reason.",
  },
  {
    id: "F19",
    title: "Daily milk sale and collection",
    roles: ["OPERATOR"],
    steps: [
      { role: "OPERATOR", action: "Record buyer and accepted quantity" },
      { role: "OPERATOR", action: "Enter rate, deductions, and slip" },
      { role: "SYSTEM", action: "Post sale and due" },
      { role: "OPERATOR", action: "Confirm actual receipt" },
    ],
    exception: "Record rejected milk separately. No automatic kg to litre conversion.",
    record: "Buyer, batch, invoice, payment, and balance.",
  },
  {
    id: "F20",
    title: "Cleaning, attendance, and repairs",
    roles: ["OPERATOR", "WORKER"],
    steps: [
      { role: "OPERATOR", action: "Assign duty or repair" },
      { role: "WORKER", action: "Record completion or fault" },
      { role: "OPERATOR", action: "Check work and hours" },
      { role: "SYSTEM", action: "Link approved cost" },
    ],
    exception: "Tag equipment unavailable until the issue is resolved.",
    record: "Checklist, shift, hours, asset, evidence, and repair cost.",
  },
  {
    id: "F21",
    title: "Close the farm day",
    roles: ["ADMIN", "OPERATOR"],
    steps: [
      { role: "SYSTEM", action: "List missing tasks and balances" },
      { role: "OPERATOR", action: "Compare stock and money" },
      { role: "ADMIN", action: "Review exceptions if any" },
      { role: "OPERATOR", action: "Confirm close" },
      { role: "SYSTEM", action: "Lock and publish report" },
    ],
    exception: "A pending or unexplained difference blocks close. Show provisional totals meanwhile.",
    record: "Signed snapshot, closing balances, and unresolved task reasons.",
  },
  {
    id: "F22",
    title: "Correct a closed entry",
    roles: ["ADMIN", "OPERATOR", "WORKER"],
    steps: [
      { role: "WORKER", action: "Flag own error if applicable" },
      { role: "OPERATOR", action: "Request correction with evidence" },
      { role: "ADMIN", action: "Independently review" },
      { role: "SYSTEM", action: "Reverse and replace entry" },
      { role: "SYSTEM", action: "Recalculate affected balances" },
      { role: "ADMIN", action: "Review revised report" },
    ],
    exception: "Rejected requests preserve the original. Posted data is not edited directly.",
    record: "Original ID, replacement, reason, actor, and version.",
  },
];

export function workflowsForRole(role: RoleFilter): Workflow[] {
  if (role === "ALL") {
    return workflows;
  }
  return workflows.filter((workflow) => workflow.roles.includes(role));
}

export function formsForRole(role: RoleFilter): Array<FormItem & { owner: Exclude<RoleFilter, "ALL"> }> {
  const owners: Array<Exclude<RoleFilter, "ALL">> =
    role === "ALL" ? ["ADMIN", "OPERATOR", "WORKER"] : [role];
  return owners.flatMap((owner) =>
    roleForms[owner].map((form) => ({ ...form, owner })),
  );
}

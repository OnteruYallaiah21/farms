import { picklistChoiceLabel, picklistItems, type PicklistId } from "@/lib/picklists";

export function PicklistOptions({
  list,
  placeholder,
}: {
  list: PicklistId;
  placeholder?: string;
}) {
  const items = picklistItems(list);
  return (
    <>
      {placeholder ? <option value="">{placeholder}</option> : null}
      {items.map((entry) => (
        <option key={entry.value} value={entry.value}>
          {picklistChoiceLabel(entry)}
        </option>
      ))}
    </>
  );
}
import Link from "next/link";

export function animalProfileLabel(animal: {
  animal_no: string;
  name?: string | null;
}): string {
  return animal.name?.trim() ? `${animal.animal_no} · ${animal.name.trim()}` : animal.animal_no;
}

export function AnimalProfileLink({
  animalId,
  animalNo,
  name,
  className = "font-medium text-[#007A5E] hover:underline",
}: {
  animalId: string;
  animalNo: string;
  name?: string | null;
  className?: string;
}) {
  return (
    <Link href={`/animals/${animalId}`} className={className}>
      {animalProfileLabel({ animal_no: animalNo, name })}
    </Link>
  );
}
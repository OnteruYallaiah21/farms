/** On this farm, buffalo is called barre (బర్రె); cattle uses standard breed (జాతి). */

export function isBuffaloSpecies(species?: string | null): boolean {
  return species === "BUFFALO" || !species;
}

export function barreFieldCaption(species?: string | null): string {
  return isBuffaloSpecies(species) ? "Barre (బర్రె)" : "Breed (జాతి)";
}
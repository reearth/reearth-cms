import { license_content } from "./content";
import type { LicenseOption } from "./options";
import { license_groups, license_options } from "./options";

export type LicenseWithContent = {
  value: string;
  label: string;
  description: string;
  content: string;
};

export type GroupedLicenseOptions = {
  label: string;
  options: LicenseOption[];
};

export const getLicenseContent = (value: string): string | null => {
  return license_content[value as keyof typeof license_content] || null;
};

export const getGroupedLicenseOptions = (): GroupedLicenseOptions[] => {
  return license_groups.map(group => ({
    label: group.label,
    options: group.values
      .map(value => license_options.find(option => option.value === value))
      .filter((option): option is LicenseOption => !!option),
  }));
};

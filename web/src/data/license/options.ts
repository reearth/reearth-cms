export type LicenseOption = {
  value: string;
  label: string;
  description: string;
  url: string;
};

export type LicenseGroup = {
  label: string;
  values: string[];
};

export const license_options: LicenseOption[] = [
  {
    value: "cc-by-4.0",
    label: "Creative Commons Attribution 4.0 International",
    description:
      "Anyone can use, share, and adapt your work for any purpose, including commercially, as long as they credit you.",
    url: "https://creativecommons.org/licenses/by/4.0/",
  },
  {
    value: "mit",
    label: "MIT License",
    description:
      "Anyone can use, change, and share your work, including in commercial or closed products – they only keep your copyright notice.",
    url: "https://opensource.org/license/mit",
  },
  {
    value: "apache-2.0",
    label: "Apache License 2.0",
    description:
      "Like MIT, plus an explicit patent grant for extra legal protection. Anyone can use it commercially; they keep notices and mark any changes.",
    url: "https://www.apache.org/licenses/LICENSE-2.0",
  },
  {
    value: "o-uda-1.0",
    label: "Open Use of Data Agreement v1.0",
    description:
      "Anyone can freely use, modify, and share your data for any purpose – they only keep the attribution notice.",
    url: "https://cdla.dev/open-use-of-data-agreement-v1-0/",
  },
  {
    value: "cc-by-sa-4.0",
    label: "Creative Commons Attribution-ShareAlike 4.0 International",
    description:
      "Anyone can use and adapt your work, including commercially, but must credit you and release their versions under this same license.",
    url: "https://creativecommons.org/licenses/by-sa/4.0/",
  },
  {
    value: "gpl-3.0",
    label: "GNU General Public License v3.0",
    description:
      "Anyone can use and modify your software, but anything they build on it must also be shared as open source under this license.",
    url: "https://www.gnu.org/licenses/gpl-3.0.html",
  },
  {
    value: "lgpl-3.0",
    label: "GNU Lesser General Public License v3.0",
    description:
      "Others can include your code in their own programs, even closed ones. Only changes to your code itself must be shared as open source.",
    url: "https://www.gnu.org/licenses/lgpl-3.0.html",
  },
  {
    value: "eupl-1.2",
    label: "European Union Public License v1.2",
    description:
      "A European open-source license. Anyone can use and modify your work, but their versions must stay open under a compatible license.",
    url: "https://joinup.ec.europa.eu/collection/eupl/eupl-text-eupl-12",
  },
  {
    value: "cc-by-nc-4.0",
    label: "Creative Commons Attribution-NonCommercial 4.0 International",
    description:
      "Anyone can share and adapt your work for non-commercial purposes only, as long as they credit you.",
    url: "https://creativecommons.org/licenses/by-nc/4.0/",
  },
];

export const license_groups: LicenseGroup[] = [
  {
    label: "Open — Free to use",
    values: ["cc-by-4.0", "mit", "apache-2.0", "o-uda-1.0"],
  },
  {
    label: "Share-alike — Derivatives stay open",
    values: ["cc-by-sa-4.0", "gpl-3.0", "lgpl-3.0", "eupl-1.2"],
  },
  {
    label: "Limited use",
    values: ["cc-by-nc-4.0"],
  },
];

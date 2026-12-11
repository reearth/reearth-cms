// Never imported: registers the dynamic license t() keys so `i18next-cli extract` (removeUnusedKeys) keeps them.
import type { TFunction } from "i18next";

export function registerLicenseTranslations(t: TFunction): void {
  t("Open — Free to use");
  t("Share-alike — Derivatives stay open");
  t("Limited use");
  t(
    "Anyone can use, share, and adapt your work for any purpose, including commercially, as long as they credit you.",
  );
  t(
    "Anyone can use, change, and share your work, including in commercial or closed products – they only keep your copyright notice.",
  );
  t(
    "Like MIT, plus an explicit patent grant for extra legal protection. Anyone can use it commercially; they keep notices and mark any changes.",
  );
  t(
    "Anyone can freely use, modify, and share your data for any purpose – they only keep the attribution notice.",
  );
  t(
    "Anyone can use and adapt your work, including commercially, but must credit you and release their versions under this same license.",
  );
  t(
    "Anyone can use and modify your software, but anything they build on it must also be shared as open source under this license.",
  );
  t(
    "Others can include your code in their own programs, even closed ones. Only changes to your code itself must be shared as open source.",
  );
  t(
    "A European open-source license. Anyone can use and modify your work, but their versions must stay open under a compatible license.",
  );
  t(
    "Anyone can share and adapt your work for non-commercial purposes only, as long as they credit you.",
  );
}

import { availableLanguages } from "./i18n";

export const LANG_OVERRIDE_QUERY_KEY = "lang";

// Dev only (the provider calls it when Constant.IS_DEV): there is no language
// setting in the UI, so `?lang=ja` forces one. Nothing is saved: without the
// query, the language comes from GetMe again.
export const getLangOverride = (): string | undefined => {
  const queryLang = new URLSearchParams(window.location.search).get(LANG_OVERRIDE_QUERY_KEY);
  return queryLang && availableLanguages.includes(queryLang) ? queryLang : undefined;
};

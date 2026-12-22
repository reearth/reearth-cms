import { useQuery } from "@apollo/client/react";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { I18nextProvider } from "react-i18next";

import { useAuth } from "@reearth-cms/auth";
import { GetLanguageDocument } from "@reearth-cms/gql/__generated__/user.generated";
import { Constant } from "@reearth-cms/utils/constant";

import i18n from "./i18n";
import { getLangOverride } from "./langOverride";

export default function Provider({ children }: { children?: ReactNode }) {
  const { isAuthenticated } = useAuth();
  const [forcedLang] = useState<string | undefined>(() =>
    Constant.IS_DEV ? getLangOverride() : undefined,
  );
  const { data } = useQuery(GetLanguageDocument, { skip: !isAuthenticated || !!forcedLang });
  const locale = data?.me?.lang;

  useEffect(() => {
    i18n.changeLanguage(forcedLang ?? (locale === "und" ? undefined : locale));
  }, [forcedLang, locale]);

  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
}

import type { Decorator, Preview } from "@storybook/react";
import type { ReactNode } from "react";
import { useEffect } from "react";
import { I18nextProvider } from "react-i18next";

import i18n from "../src/i18n/i18n";

import "@ant-design/v5-patch-for-react-19";
import "antd/dist/reset.css";
import "../src/index.css";

type I18nProps = {
  locale: string;
  children: ReactNode;
};

// The app's i18n Provider reads the language from the signed-in user, which stories don't have,
// so the language comes from the toolbar instead.
const I18n: React.FC<I18nProps> = ({ locale, children }) => {
  useEffect(() => {
    i18n.changeLanguage(locale);
  }, [locale]);

  return <I18nextProvider i18n={i18n}>{children}</I18nextProvider>;
};

const withI18n: Decorator = (Story, context) => (
  <I18n locale={context.globals.locale}>
    <Story />
  </I18n>
);

const preview: Preview = {
  decorators: [withI18n],
  globalTypes: {
    locale: {
      description: "Language",
      toolbar: {
        icon: "globe",
        items: [
          { value: "en", title: "English" },
          { value: "ja", title: "日本語" },
        ],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: {
    locale: "en",
  },
  parameters: {
    actions: { argTypesRegex: "^on[A-Z].*" },
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/,
      },
    },
  },
};

export default preview;

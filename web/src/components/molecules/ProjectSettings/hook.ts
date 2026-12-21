import { useCallback, useRef } from "react";
import { runes } from "runes2";

import { useT } from "@reearth-cms/i18n";
import { Constant } from "@reearth-cms/utils/constant";
import { RegexUtils } from "@reearth-cms/utils/regex";

type AliasCheck = (alias: string) => Promise<boolean>;

export default (
  onProjectAliasCheck: AliasCheck,
  originalAlias?: string,
  originalDescription?: string,
) => {
  const t = useT();

  // availability is per workspace and the checker is recreated per workspace, so key the cache by it;
  // the shell-owned creation modal stays mounted across workspace switches
  const aliasCache = useRef<WeakMap<AliasCheck, Map<string, boolean>>>(new WeakMap());

  const aliasValidate = useCallback(
    async (value: string) => {
      let prevAliases = aliasCache.current.get(onProjectAliasCheck);
      if (!prevAliases) {
        prevAliases = new Map();
        aliasCache.current.set(onProjectAliasCheck, prevAliases);
      }

      // empty value, throw error
      if (!value) return Promise.reject(t("{{field}} field is required!", { field: "alias" }));

      // equal original value, then bypass
      if (!!originalAlias && originalAlias === value) return Promise.resolve();

      // use previous validation
      if (prevAliases.has(value)) {
        return prevAliases.get(value)
          ? Promise.resolve()
          : Promise.reject(t("Project alias is already taken"));
      }

      // check length of alias in range
      if (
        value.length < Constant.PROJECT_ALIAS.MIN_LENGTH ||
        value.length > Constant.PROJECT_ALIAS.MAX_LENGTH
      ) {
        return Promise.reject(
          t(`Your alias must be between {{min}} and {{max}} characters long.`, {
            min: Constant.PROJECT_ALIAS.MIN_LENGTH,
            max: Constant.PROJECT_ALIAS.MAX_LENGTH,
          }),
        );
      }

      // check illegal characters
      if (!RegexUtils.ALIAS_REGEX.test(value)) {
        return Promise.reject(
          t(
            "Alias is invalid. Please use lowercase alphanumeric, hyphen and underscore characters only.",
          ),
        );
      }

      // duplicate alias
      const checkResult = await onProjectAliasCheck(value);
      if (!checkResult) {
        prevAliases.set(value, false);
        return Promise.reject(t("Project alias is already taken"));
      }

      prevAliases.set(value, true);

      return Promise.resolve();
    },
    [onProjectAliasCheck, originalAlias, t],
  );

  // availability changes as projects are created, renamed or deleted, so long-lived callers reset between sessions
  const resetAliasCache = useCallback<() => void>(() => {
    aliasCache.current = new WeakMap();
  }, []);

  // the server and Integration API accept any length, so an existing longer description must not block saving other fields
  const descriptionValidate = useCallback(
    async (value: string | undefined, field: string) => {
      if (!value || value === originalDescription) return Promise.resolve();
      if (runes(value).length > Constant.PROJECT_DESCRIPTION.MAX_LENGTH) {
        return Promise.reject(t("Maximum length error", { field }));
      }
      return Promise.resolve();
    },
    [originalDescription, t],
  );

  return {
    aliasValidate,
    descriptionValidate,
    resetAliasCache,
  };
};

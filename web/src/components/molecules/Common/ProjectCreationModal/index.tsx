import styled from "@emotion/styled";
import React, { useCallback, useMemo, useState, useEffect, useRef } from "react";

import Button from "@reearth-cms/components/atoms/Button";
import Form from "@reearth-cms/components/atoms/Form";
import Input from "@reearth-cms/components/atoms/Input";
import Modal from "@reearth-cms/components/atoms/Modal";
import Radio from "@reearth-cms/components/atoms/Radio";
import Select from "@reearth-cms/components/atoms/Select";
import type { SelectProps } from "@reearth-cms/components/atoms/Select";
import TextArea from "@reearth-cms/components/atoms/TextArea";
import { keyAutoFill, keyReplace } from "@reearth-cms/components/molecules/Common/Form/utils";
import LicenseOptionItem from "@reearth-cms/components/molecules/Common/LicenseOptionItem";
import useHook from "@reearth-cms/components/molecules/ProjectSettings/hook";
import { getGroupedLicenseOptions, getLicenseContent } from "@reearth-cms/data/license";
import { ProjectVisibility } from "@reearth-cms/gql/__generated__/graphql.generated";
import { useT } from "@reearth-cms/i18n";
import { Constant } from "@reearth-cms/utils/constant";
import { AntdToken } from "@reearth-cms/utils/style";

export type FormValues = {
  name: string;
  alias: string;
  visibility: ProjectVisibility;
  description: string;
  license: string;
};

// license starts unset so the select shows its placeholder; it is normalized to "" on submit.
type FormFields = Omit<FormValues, "license"> & { license?: string };

// Covers both group entries (label + options) and selectable entries (value + description).
type LicenseSelectOption = {
  label: string;
  value?: string | null;
  description?: string;
  url?: string;
  options?: LicenseSelectOption[];
};

type Props = {
  privateProjectsAllowed?: boolean;
  open: boolean;
  onClose: () => void;
  onSubmit: (values: FormValues) => Promise<void>;
  onProjectAliasCheck: (alias: string) => Promise<boolean>;
};

const LICENSE_LIST_MAX_HEIGHT = 400;

const initialValues: FormFields = {
  name: "",
  alias: "",
  visibility: ProjectVisibility.Public,
  description: "",
};

const ProjectCreationModal: React.FC<Props> = ({
  privateProjectsAllowed,
  open,
  onClose,
  onSubmit,
  onProjectAliasCheck,
}) => {
  const t = useT();
  const [form] = Form.useForm<FormFields>();
  const [isLoading, setIsLoading] = useState(false);
  const [isDisabled, setIsDisabled] = useState(true);
  const { aliasValidate, descriptionValidate, resetAliasCache } = useHook(onProjectAliasCheck);

  // the modal stays mounted between openings, so re-check availability each session
  useEffect(() => {
    if (open) resetAliasCache();
  }, [open, resetAliasCache]);

  const timeout = useRef<ReturnType<typeof setTimeout> | null>(null);
  const values = Form.useWatch<FormFields | undefined>([], form);
  const isEmpty = !values?.name && !values?.alias;
  // Disable submit as soon as both fields are cleared (adjust state during render)
  if (isEmpty && !isDisabled) {
    setIsDisabled(true);
  }
  useEffect(() => {
    if (timeout.current) {
      clearTimeout(timeout.current);
      timeout.current = null;
    }
    if (isEmpty) return;
    const validate = () => {
      form
        .validateFields()
        .then(() => setIsDisabled(false))
        .catch(() => setIsDisabled(true));
    };
    timeout.current = setTimeout(validate, 300);
    return () => {
      if (timeout.current) {
        clearTimeout(timeout.current);
      }
    };
  }, [form, isEmpty, values]);

  const handleNameChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      keyAutoFill(e, { form, key: "alias" });
    },
    [form],
  );

  const handleAliasChange = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      keyReplace(e, { form, key: "alias" });
    },
    [form],
  );

  const handleSubmit = useCallback(async () => {
    setIsLoading(true);
    setIsDisabled(true);
    try {
      const values = await form.validateFields();
      await onSubmit({ ...values, license: values.license ?? "" });
      onClose();
      form.resetFields();
    } catch (_) {
      setIsDisabled(false);
    } finally {
      setIsLoading(false);
    }
  }, [form, onClose, onSubmit]);

  const licenseOptions: LicenseSelectOption[] = useMemo(
    () => [
      {
        value: "",
        label: t("No license"),
        description: t(
          "Keep all rights reserved — you can select a license or create your own later.",
        ),
      },
      ...getGroupedLicenseOptions().map(group => ({
        label: t(group.label),
        options: group.options.map(option => ({
          value: getLicenseContent(option.value),
          label: option.label,
          description: t(option.description),
          url: option.url,
        })),
      })),
    ],
    [t],
  );

  const renderLicenseOption: SelectProps<string, LicenseSelectOption>["optionRender"] = option => (
    <LicenseOptionItem
      label={option.data.label}
      description={option.data.description ?? ""}
      url={option.data.url}
    />
  );

  const handleClose = useCallback(() => {
    onClose();
    form.resetFields();
    setIsDisabled(true);
  }, [form, onClose]);

  return (
    <Modal
      open={open}
      onCancel={handleClose}
      footer={[
        <Button key="cancel" onClick={handleClose} disabled={isLoading}>
          {t("Cancel")}
        </Button>,
        <Button
          key="ok"
          type="primary"
          loading={isLoading}
          onClick={handleSubmit}
          disabled={isDisabled}>
          {t("OK")}
        </Button>,
      ]}>
      <Form form={form} layout="vertical" initialValues={initialValues} validateTrigger="">
        <Form.Item
          name="name"
          label={t("Project name")}
          rules={[{ required: true, message: t("Please input the name of project!") }]}>
          <Input onChange={handleNameChange} />
        </Form.Item>
        <Form.Item
          name="alias"
          label={t("Project alias")}
          extra={t(
            "Used to create the project URL. Must be unique, {{min}}–{{max}} characters long, and use only lowercase letters, numbers, hyphens, and underscores.",
            { min: Constant.PROJECT_ALIAS.MIN_LENGTH, max: Constant.PROJECT_ALIAS.MAX_LENGTH },
          )}
          rules={[{ validator: async (_, value) => await aliasValidate(value) }]}>
          <Input
            onChange={handleAliasChange}
            showCount
            maxLength={Constant.PROJECT_ALIAS.MAX_LENGTH}
          />
        </Form.Item>
        <Form.Item
          name="visibility"
          label={t("Project visibility")}
          extra={t(
            "Public projects are visible to everyone. Private projects are only accessible to workspace members.",
          )}
          rules={[
            { required: true, message: t("Please choose the visibility settings of the project!") },
          ]}>
          <StyledRadioGroup defaultValue={ProjectVisibility.Public}>
            <Radio value={ProjectVisibility.Public}>{t("PUBLIC")}</Radio>
            <Radio value={ProjectVisibility.Private} disabled={!privateProjectsAllowed}>
              {t("Private")}
            </Radio>
          </StyledRadioGroup>
        </Form.Item>
        <Form.Item
          name="description"
          label={t("About")}
          extra={t(
            "Provide a short summary describing the purpose or key features of this project.",
          )}
          rules={[
            {
              validator: async (_, value?: string) => await descriptionValidate(value, t("About")),
            },
          ]}>
          <DescriptionTextArea
            rows={4}
            showCount
            maxLength={Constant.PROJECT_DESCRIPTION.MAX_LENGTH}
          />
        </Form.Item>
        <Form.Item
          name="license"
          label={t("Project license")}
          extra={t(
            "We strongly recommend selecting a license to clarify how others can use your work and to protect your rights as the creator.",
          )}>
          <Select<string, LicenseSelectOption>
            placeholder={t("Select a license")}
            options={licenseOptions}
            optionRender={renderLicenseOption}
            listHeight={LICENSE_LIST_MAX_HEIGHT}
          />
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default ProjectCreationModal;

const StyledRadioGroup = styled(Radio.Group)`
  display: flex;
  flex-direction: column;
  gap: ${AntdToken.SPACING.XS}px;
`;

// antd draws the counter absolutely below the textarea; reserve its line so it doesn't cover the extra hint
const DescriptionTextArea = styled(TextArea)`
  margin-bottom: ${AntdToken.LINE_HEIGHT.BASE}px;
`;

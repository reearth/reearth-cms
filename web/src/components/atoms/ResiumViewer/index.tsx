import styled from "@emotion/styled";
import { Cesium3DTileFeature, JulianDate, Entity } from "cesium";
import type { Property as CesiumProperty } from "cesium";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { CesiumMovementEvent, RootEventTarget } from "resium";
import { Viewer } from "resium";

import InfoBox from "@reearth-cms/components/molecules/Asset/InfoBox";
import type { CesiumViewerRef } from "@reearth-cms/components/molecules/Asset/types";
import type { Property } from "@reearth-cms/components/molecules/Asset/Viewers/MvtViewer/Imagery";
import type { WorkspaceSettings } from "@reearth-cms/components/molecules/Workspace/types";
import { useT } from "@reearth-cms/i18n";

import { imageryGet, syncIonLogoCredit, terrainGet } from "./provider";
import { sortProperties } from "./sortProperty";

type Props = {
  viewerRef: CesiumViewerRef;
  children: React.ReactNode;
  properties?: Property;
  showDescription?: boolean;
  onSelect?: (id?: string) => void;
  workspaceSettings: WorkspaceSettings;
};

const ResiumViewer: React.FC<Props> = ({
  viewerRef,
  children,
  properties: passedProps,
  showDescription,
  onSelect,
  workspaceSettings,
}) => {
  const t = useT();
  const [properties, setProperties] = useState<Property | undefined>(() =>
    passedProps ? sortProperties(passedProps) : undefined,
  );
  const [infoBoxVisibility, setInfoBoxVisibility] = useState(!!passedProps);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [isLoading, setIsLoading] = useState(true);
  const [viewerKey, setViewerKey] = useState(0);
  const mvtClickedFlag = useRef(false);

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const setSortedProperties = useCallback((properties: any) => {
    setProperties(sortProperties(properties));
  }, []);

  const handleClick = useCallback(
    (_movement: CesiumMovementEvent, target: RootEventTarget) => {
      if (mvtClickedFlag.current) {
        mvtClickedFlag.current = false;
        return;
      } else if (!target) {
        setSortedProperties(undefined);
        onSelect?.(undefined);
        setInfoBoxVisibility(false);
        return;
      }

      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      let props: any = {};
      if (target instanceof Cesium3DTileFeature) {
        const propertyIds = target.getPropertyIds();
        const length = propertyIds.length;
        for (let i = 0; i < length; ++i) {
          const propertyId = propertyIds[i];
          props[propertyId] = target.getProperty(propertyId);
        }
        onSelect?.(String(target.featureId));
        setTitle(props["name"]);
      } else if (target.id instanceof Entity) {
        const entity = target.id;
        setTitle(entity.id);
        onSelect?.(entity.id);
        // Cesium 1.146 mistypes Entity.description as string; at runtime it is still a Property
        const description = entity.description as CesiumProperty | undefined;
        setDescription(showDescription ? description?.getValue(JulianDate.now()) : "");
        props = entity.properties?.getValue(JulianDate.now());
      }

      setInfoBoxVisibility(true);
      setSortedProperties(props);
    },
    [onSelect, setSortedProperties, showDescription],
  );

  const handleClose = useCallback(() => {
    setInfoBoxVisibility(false);
  }, []);

  // Show the properties picked from MVT imagery whenever they are passed in
  const [prevPassedProps, setPrevPassedProps] = useState(passedProps);
  if (passedProps !== prevPassedProps) {
    setPrevPassedProps(passedProps);
    if (passedProps) {
      setSortedProperties(passedProps);
      setInfoBoxVisibility(true);
    }
  }

  useEffect(() => {
    if (passedProps) {
      // Skip the Cesium click event that accompanies this MVT pick
      mvtClickedFlag.current = true;
    }
  }, [passedProps]);

  useEffect(() => {
    let retryCount = 0;
    const maxRetries = 5;
    const retryDelay = 500;
    let timeout: NodeJS.Timeout;
    let hasRemounted = false;

    const checkViewer = () => {
      const viewer = viewerRef.current?.cesiumElement;
      if (viewer && !viewer.isDestroyed?.()) {
        setIsLoading(false);
      } else if (retryCount < maxRetries) {
        retryCount++;
        timeout = setTimeout(checkViewer, retryDelay);
      } else {
        console.warn(`Cesium Viewer was not initialized after ${retryCount} retries.`);
      }
      if (viewer?.isDestroyed?.() && !hasRemounted) {
        hasRemounted = true;
        setViewerKey(prev => prev + 1);
      }
    };
    checkViewer();

    return () => clearTimeout(timeout);
  }, [viewerRef]);

  const imagery = useMemo(() => {
    // Always return at least the default provider so Cesium never falls back to
    // its built-in Ion base imagery (asset 2), which 401s now that the Ion token is gone.
    return imageryGet(workspaceSettings.tiles?.resources ?? []);
  }, [workspaceSettings.tiles]);

  const terrain = useMemo(() => {
    return workspaceSettings.terrains?.enabled
      ? terrainGet(workspaceSettings.terrains.resources)
      : [];
  }, [workspaceSettings.terrains]);

  useEffect(() => {
    syncIonLogoCredit(
      workspaceSettings.terrains?.enabled ? workspaceSettings.terrains.resources : [],
    );
  }, [workspaceSettings.terrains]);

  return (
    <Container>
      {isLoading && <LoadingOverlay>{t("Loading")}</LoadingOverlay>}
      <StyledViewer
        key={viewerKey}
        navigationHelpButton={false}
        homeButton={false}
        projectionPicker={false}
        sceneModePicker={false}
        baseLayerPicker={true}
        imageryProviderViewModels={imagery}
        selectedImageryProviderViewModel={imagery[0]}
        selectedTerrainProviderViewModel={terrain[1]}
        terrainProviderViewModels={terrain}
        fullscreenButton={false}
        vrButton={false}
        selectionIndicator={false}
        timeline={false}
        animation={false}
        geocoder={false}
        shouldAnimate={true}
        onClick={handleClick}
        infoBox={false}
        hidden={isLoading}
        ref={viewerRef}>
        {children}
      </StyledViewer>
      <InfoBox
        infoBoxProps={properties}
        infoBoxVisibility={infoBoxVisibility}
        title={title}
        description={description}
        onClose={handleClose}
      />
    </Container>
  );
};

export default ResiumViewer;

const Container = styled.div`
  position: relative;
`;

const StyledViewer = styled(Viewer)<{ hidden?: boolean }>`
  visibility: ${({ hidden }) => (hidden ? "hidden" : "visible")};
  /* No ancestor has a definite height, so Cesium's height: 100% chain never resolves */
  aspect-ratio: 2 / 1;
  .cesium-widget canvas {
    /* An inline canvas leaves baseline space below it */
    display: block;
  }
  .cesium-baseLayerPicker-dropDown {
    box-sizing: content-box;
  }
  .cesium-baseLayerPicker-choices {
    text-align: left;
  }
`;

const LoadingOverlay = styled.div`
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
`;

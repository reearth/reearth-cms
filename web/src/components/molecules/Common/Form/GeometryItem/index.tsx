import styled from "@emotion/styled";
import type { OnMount, BeforeMount, Monaco } from "@monaco-editor/react";
import MonacoEditor from "@monaco-editor/react";
import Ajv from "ajv";
import axios from "axios";
import type { editor } from "monaco-editor";
import "ol/ol.css";
import { Map, View } from "ol";
import { defaults as defaultControls, Attribution } from "ol/control";
import { GeoJSON } from "ol/format";
import type { Circle, LineString, Point, Polygon } from "ol/geom";
import { fromCircle } from "ol/geom/Polygon";
import { defaults, Draw } from "ol/interaction";
import { createBox } from "ol/interaction/Draw";
import { Tile as TileLayer, Vector as VectorLayer } from "ol/layer";
import { fromLonLat } from "ol/proj";
import { Vector as VectorSource, OSM } from "ol/source";
import { Icon as IconStyle, Fill, Stroke, Style } from "ol/style";
import { useCallback, useEffect, useId, useMemo, useState, useRef } from "react";
import type { ResizeCallbackData } from "react-resizable";
import { Resizable } from "react-resizable";

import Button from "@reearth-cms/components/atoms/Button";
import Checkbox from "@reearth-cms/components/atoms/Checkbox";
import Icon from "@reearth-cms/components/atoms/Icon";
import mapPinFilled from "@reearth-cms/components/atoms/Icon/Icons/mapPinFilled.svg";
import { useModal } from "@reearth-cms/components/atoms/Modal";
import Search from "@reearth-cms/components/atoms/Search";
import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import Typography from "@reearth-cms/components/atoms/Typography";
import type {
  ObjectSupportedType,
  EditorSupportedType,
} from "@reearth-cms/components/molecules/Schema/types";
import { useT } from "@reearth-cms/i18n";
import { Constant } from "@reearth-cms/utils/constant";
import { registerJsonSchema } from "@reearth-cms/utils/monacoJsonSchemas";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

import schema from "./schema";

const { Text } = Typography;

const ajv = new Ajv();
const validate = ajv.compile(schema);

const { DISABLE_GEOMETRY_WARNING } = Constant.LOCAL_STORAGE_KEY;

const GEO_TYPE_MAP = {
  POINT: "Point",
  MULTIPOINT: "MultiPoint",
  LINESTRING: "LineString",
  MULTILINESTRING: "MultiLineString",
  POLYGON: "Polygon",
  MULTIPOLYGON: "MultiPolygon",
  GEOMETRYCOLLECTION: "GeometryCollection",
  ANY: "Point",
} as const;

type DrawType = "Point" | "LineString" | "Polygon" | "Circle" | "Rectangle";

type Props = {
  value?: string | null;
  onChange?: (value: string) => void;
  supportedTypes?: ObjectSupportedType[] | EditorSupportedType;
  isEditor: boolean;
  disabled?: boolean;
  errorAdd?: () => void;
  errorDelete?: () => void;
};

const GeometryItem: React.FC<Props> = ({
  value,
  onChange,
  supportedTypes,
  isEditor,
  disabled,
  errorAdd,
  errorDelete,
}) => {
  const t = useT();
  const modelId = useId();
  const modelPath = `geometry-legacy/${modelId}.json`;
  const { confirm } = useModal();

  const editorRef = useRef<editor.IStandaloneCodeEditor | null>(null);
  const monacoRef = useRef<Monaco | null>(null);

  const mapRef = useRef<Map | null>(null);
  const mapContainerRef = useRef<HTMLDivElement>(null);
  const isInitRef = useRef(true);

  const [sketchType, setSketchType] = useState<DrawType>();
  const drawRef = useRef<Draw | null>(null);

  const setType = useCallback((drawType?: DrawType) => {
    setSketchType(drawType);
    if (drawRef.current) mapRef.current?.removeInteraction(drawRef.current);
    if (drawType) {
      const isRectangle = drawType === "Rectangle";
      const draw = new Draw({
        source: new VectorSource(),
        type: isRectangle ? "Circle" : drawType,
        style: {
          "stroke-width": 3,
          "stroke-color": AntdColor.BLUE.BLUE_5,
          "stroke-line-dash": [5, 10],
          "fill-color": `${AntdColor.BLUE.BLUE_5}40`,
        },
        geometryFunction: isRectangle ? createBox() : undefined,
      });
      drawRef.current = draw;
      mapRef.current?.addInteraction(draw);
      draw.on("drawend", event => {
        let geometry = event.feature.getGeometry();
        if (!geometry) return;
        let type = event.feature.getGeometry()?.getType();
        if (type === "Circle") {
          geometry = fromCircle(event.feature.getGeometry() as Circle);
          type = "Polygon";
        }
        const coordinates = (geometry as Point | LineString | Polygon)
          .transform("EPSG:3857", "EPSG:4326")
          .getCoordinates();
        const value = JSON.stringify({ type, coordinates }, null, 2);
        editorRef.current?.setValue(value);
        // Equivalent to setType(): finish sketching and remove this interaction
        setSketchType(undefined);
        mapRef.current?.removeInteraction(draw);
      });
    }
  }, []);

  const copyButtonClick = useCallback(() => {
    const value = editorRef.current?.getValue();
    if (value) navigator.clipboard.writeText(value);
  }, []);

  const deleteButtonClick = useCallback(() => {
    editorRef.current?.setValue("");
    setType();
  }, [setType]);

  const options = useMemo(
    () =>
      ({
        bracketPairColorization: {
          enabled: true,
        },
        minimap: {
          enabled: false,
        },
        readOnly: disabled || isEditor,
        readOnlyMessage: { value: t("Cannot edit in read-only editor") },
        wordWrap: "on",
        scrollBeyondLastLine: false,
        glyphMargin: true,
        lineNumbersMinChars: 3,
        folding: false,
        tabSize: 2,
      }) as const,
    [disabled, isEditor, t],
  );

  const handleEditorWillMount: BeforeMount = useCallback(() => {
    registerJsonSchema({
      uri: "inmemory://schemas/geometry-legacy",
      fileMatch: ["geometry-legacy/*"],
      schema,
    });
  }, []);

  const handleEditorDidMount: OnMount = useCallback((editor, monaco) => {
    editorRef.current = editor;
    monacoRef.current = monaco;
  }, []);

  const [hasError, setHasError] = useState(false);

  const handleErrorAdd = useCallback(() => {
    setHasError(true);
    errorAdd?.();
  }, [errorAdd]);

  const handleErrorDelete = useCallback(() => {
    setHasError(false);
    errorDelete?.();
  }, [errorDelete]);

  const allErrorRemove = useCallback(() => {
    if (!editorRef.current) return;
    const model = editorRef.current.getModel();
    const decorations = model?.getAllMarginDecorations();
    if (decorations) {
      editorRef.current.removeDecorations(decorations.map(decoration => decoration.id));
    }
  }, []);

  const errorShow = useCallback((startLine: number, endLine: number) => {
    if (!editorRef.current || !monacoRef.current) return;
    editorRef.current.createDecorationsCollection([
      {
        range: new monacoRef.current.Range(startLine, 1, endLine, 1),
        options: {
          glyphMarginClassName: "glyphMargin",
        },
      },
    ]);
  }, []);

  const handleEditorValidation = useCallback(
    (markers: editor.IMarker[]) => {
      allErrorRemove();
      if (markers.length > 0) {
        markers.forEach(marker => errorShow(marker.startLineNumber, marker.endLineNumber));
        handleErrorAdd();
      } else {
        handleErrorDelete();
      }
    },
    [allErrorRemove, errorShow, handleErrorAdd, handleErrorDelete],
  );

  const typeCheck = useCallback(
    (newValue?: string) => {
      if (newValue && supportedTypes) {
        try {
          const valueJson: {
            type?: (typeof GEO_TYPE_MAP)[keyof typeof GEO_TYPE_MAP];
          } = JSON.parse(newValue);
          const isValid = validate(valueJson);
          if (isValid && valueJson.type) {
            const convertedTypes = Array.isArray(supportedTypes)
              ? supportedTypes.map(type => GEO_TYPE_MAP[type])
              : supportedTypes === "ANY"
                ? [GEO_TYPE_MAP.POINT, GEO_TYPE_MAP.LINESTRING, GEO_TYPE_MAP.POLYGON]
                : [GEO_TYPE_MAP[supportedTypes]];
            if (convertedTypes.includes(valueJson.type)) {
              handleErrorDelete();
              return;
            }
          }
          throw new Error();
        } catch (_) {
          handleErrorAdd();
        }
      } else {
        handleErrorDelete();
      }
    },
    [handleErrorAdd, handleErrorDelete, supportedTypes],
  );

  const handleEditorOnChange = useCallback(
    (value?: string) => {
      onChange?.(value ?? "");
      typeCheck(value);
    },
    [onChange, typeCheck],
  );

  const [currentValue, setCurrentValue] = useState("");
  useEffect(() => {
    if (value === currentValue) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- typeCheck also notifies the parent via errorAdd/errorDelete, which cannot run during render
      typeCheck(value);
    }
    setCurrentValue(value ?? "");
  }, [currentValue, typeCheck, value]);

  const placeholderContent = useMemo(() => {
    const key = Array.isArray(supportedTypes) ? supportedTypes[0] : (supportedTypes ?? "POINT");
    const obj: {
      type: string;
      coordinates?: unknown;
      geometries?: unknown;
    } = { type: GEO_TYPE_MAP[key] };
    if (key === "GEOMETRYCOLLECTION") {
      obj.geometries = [
        {
          type: "Point",
          coordinates: [],
        },
      ];
    } else {
      obj.coordinates = [];
    }
    return JSON.stringify(obj, null, 2);
  }, [supportedTypes]);

  useEffect(() => {
    if (mapContainerRef.current) {
      const osmLayer = new TileLayer({
        preload: Infinity,
        source: new OSM({
          attributions:
            'Map data from <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
        }),
      });

      const view = new View({
        center: [15558259.273856968, 4256979.356855129],
        zoom: 3,
      });

      const map = new Map({
        target: mapContainerRef.current,
        layers: [osmLayer],
        view,
        controls: defaultControls({ zoom: false, rotate: false, attribution: false }).extend([
          new Attribution({ collapsible: false }),
        ]),
        interactions: defaults({
          doubleClickZoom: false,
        }),
      });
      mapRef.current = map;

      return () => {
        map.setTarget(undefined);
        mapRef.current = null;
        isInitRef.current = true;
      };
    }
  }, []);

  const [isSearching, setIsSearching] = useState(false);

  const handleSearch = useCallback(async (q: string) => {
    if (!q) return;
    setIsSearching(true);
    try {
      const { data } = await axios.get("https://nominatim.openstreetmap.org/search", {
        params: { format: "json", q },
      });
      if (data.length) {
        mapRef.current?.getView().animate({
          zoom: Math.min(data[0].place_rank, 17),
          center: fromLonLat([Number(data[0].lon), Number(data[0].lat)]),
          duration: 0,
        });
      }
    } catch (e) {
      console.error(e);
    } finally {
      setIsSearching(false);
    }
  }, []);

  const handleConfirm = useCallback(
    (newSketchType: DrawType) => {
      confirm({
        title: t("You are entering a new value"),
        content: (
          <div>
            <p>
              {t("This action will replace the previously entered value. Do you want to continue?")}
            </p>
            <Checkbox
              onChange={e => {
                if (e.target.checked) {
                  localStorage.setItem(DISABLE_GEOMETRY_WARNING, "true");
                } else {
                  localStorage.removeItem(DISABLE_GEOMETRY_WARNING);
                }
              }}>
              {t("Do not show this again")}
            </Checkbox>
          </div>
        ),
        okText: t("Continue"),
        onOk() {
          setType(newSketchType);
        },
      });
    },
    [confirm, setType, t],
  );

  const sketchButtonClick = useCallback(
    (newSketchType: DrawType) => {
      if (sketchType === newSketchType) {
        setType();
      } else if (value && !localStorage.getItem(DISABLE_GEOMETRY_WARNING)) {
        handleConfirm(newSketchType);
      } else {
        setType(newSketchType);
      }
    },
    [handleConfirm, setType, sketchType, value],
  );

  const handleZoom = useCallback((delta: number) => {
    const zoom = mapRef.current?.getView().getZoom();
    if (zoom) {
      mapRef.current?.getView().animate({
        zoom: zoom + delta,
        duration: 200,
      });
    }
  }, []);

  const handleZoomIn = useCallback(() => {
    handleZoom(1);
  }, [handleZoom]);

  const handleZoomOut = useCallback(() => {
    handleZoom(-1);
  }, [handleZoom]);

  const GeoJSONConvert = useCallback((value: string) => {
    try {
      const geometry = JSON.parse(value);
      const isValid = validate(geometry);
      if (!isValid) return;
      return {
        type: "Feature",
        geometry,
      };
    } catch (_) {
      return;
    }
  }, []);

  const sketch = useCallback(
    (value: string) => {
      const layers = mapRef.current?.getLayers();
      layers?.forEach((layer, index) => {
        if (index > 0) {
          mapRef.current?.removeLayer(layer);
        }
      });

      const newLayer = GeoJSONConvert(value);

      if (newLayer) {
        const features = new GeoJSON({ featureProjection: "EPSG:3857" }).readFeatures(newLayer);
        const source = new VectorSource({ features });
        const vectorLayer = new VectorLayer({
          source,
          style: new Style({
            image: new IconStyle({ src: mapPinFilled, color: AntdColor.NEUTRAL.TEXT }),
            stroke: new Stroke({
              color: AntdColor.NEUTRAL.TEXT,
              width: 2,
            }),
            fill: new Fill({
              color: AntdColor.NEUTRAL.TEXT_QUATERNARY,
            }),
          }),
        });
        mapRef.current?.addLayer(vectorLayer);
        if (isInitRef.current || !isEditor) {
          const feature = source.getExtent();
          try {
            if (feature) {
              mapRef.current
                ?.getView()
                .fit(feature, { padding: [100, 100, 100, 100], minResolution: 5 });
            }
          } catch (e) {
            console.error(e);
          }
        }
      }
    },
    [GeoJSONConvert, isEditor],
  );

  useEffect(() => {
    if (value !== undefined) {
      if (typeof value === "string" && !hasError) {
        sketch(value);
      }
      isInitRef.current = false;
    }
  }, [sketch, value, hasError]);

  const minWidth = useMemo(() => 280, []);
  const [width, setWidth] = useState(minWidth);
  const [maxWidth, setMaxWidth] = useState(Infinity);
  const fieldRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const maxWidthUpdate = () => {
      const width = fieldRef.current?.getBoundingClientRect().width;
      if (width) setMaxWidth(width);
    };
    maxWidthUpdate();
    window.addEventListener("resize", maxWidthUpdate);
    return () => window.removeEventListener("resize", maxWidthUpdate);
  }, []);

  const onResize = (_: unknown, { size }: ResizeCallbackData) => {
    setWidth(size.width);
  };

  return (
    <Container>
      <GeometryField ref={fieldRef}>
        <StyledResizable
          width={width}
          minConstraints={[minWidth, 0]}
          maxConstraints={[maxWidth, 0]}
          onResize={onResize}
          handle={<span className="react-resizable-handle" />}>
          <EditorWrapper hasError={hasError} width={width}>
            <EditorButtons>
              <Tooltip title={t("Value copied!!")} trigger={"click"}>
                <EditorButton
                  icon={<Icon icon="editorCopy" size={AntdToken.FONT.SIZE_SM} />}
                  size="small"
                  onClick={copyButtonClick}
                  disabled={!currentValue}
                />
              </Tooltip>
              {!disabled && (
                <EditorButton
                  icon={<Icon icon="trash" size={AntdToken.FONT.SIZE_SM} />}
                  size="small"
                  onClick={deleteButtonClick}
                  disabled={!currentValue}
                />
              )}
            </EditorButtons>
            <MonacoEditor
              height="100%"
              path={modelPath}
              language={"json"}
              options={options}
              value={currentValue}
              beforeMount={handleEditorWillMount}
              onMount={handleEditorDidMount}
              onChange={handleEditorOnChange}
              onValidate={handleEditorValidation}
            />
            <Placeholder isEmpty={!value}>{placeholderContent}</Placeholder>
          </EditorWrapper>
        </StyledResizable>
        <ViewerWrapper>
          {!disabled && (
            <StyledSearch
              allowClear
              size="small"
              placeholder={t("Search location")}
              onSearch={handleSearch}
              loading={isSearching}
            />
          )}
          <ViewerButtons>
            {isEditor && !disabled && (
              <GeoButtons>
                {(supportedTypes === "POINT" || supportedTypes === "ANY") && (
                  <GeoButton
                    icon={<Icon icon="mapPin" size={22} />}
                    onClick={() => {
                      sketchButtonClick("Point");
                    }}
                    selected={sketchType === "Point"}
                  />
                )}
                {(supportedTypes === "LINESTRING" || supportedTypes === "ANY") && (
                  <GeoButton
                    icon={<Icon icon="lineString" size={26} />}
                    onClick={() => {
                      sketchButtonClick("LineString");
                    }}
                    selected={sketchType === "LineString"}
                  />
                )}
                {(supportedTypes === "POLYGON" || supportedTypes === "ANY") && (
                  <GeoButton
                    icon={<Icon icon="polygon" size={25} />}
                    onClick={() => {
                      sketchButtonClick("Polygon");
                    }}
                    selected={sketchType === "Polygon"}
                  />
                )}
                {supportedTypes === "ANY" && (
                  <GeoButton
                    icon={<Icon icon="circle" size={22} />}
                    onClick={() => {
                      sketchButtonClick("Circle");
                    }}
                    selected={sketchType === "Circle"}
                  />
                )}
                {supportedTypes === "ANY" && (
                  <GeoButton
                    icon={<Icon icon="rectangle" size={18} />}
                    onClick={() => {
                      sketchButtonClick("Rectangle");
                    }}
                    selected={sketchType === "Rectangle"}
                  />
                )}
              </GeoButtons>
            )}
            <ZoomButtons>
              <Button icon={<Icon icon="plus" />} onClick={handleZoomIn} />
              <Button icon={<Icon icon="minus" />} onClick={handleZoomOut} />
            </ZoomButtons>
          </ViewerButtons>
          <MapContainer ref={mapContainerRef} className="map-container" isDrawing={!!sketchType} />
        </ViewerWrapper>
      </GeometryField>
      {hasError && <Text type="danger">{t("GeoJSON type mismatch, please check your input")}</Text>}
    </Container>
  );
};

export default GeometryItem;

const Container = styled.div`
  flex: 1;
`;

const GeometryField = styled.div`
  display: flex;
  aspect-ratio: 1.86 / 1;
  box-shadow: 0px 2px 8px 0px ${AntdColor.NEUTRAL.FILL};
`;

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const StyledResizable = styled(Resizable as any)`
  .react-resizable-handle {
    position: absolute;
    right: -5px;
    bottom: 0;
    z-index: 1;
    width: 10px;
    height: 100%;
    cursor: col-resize;
  }
`;

const EditorWrapper = styled.div<{ hasError: boolean; width: number }>`
  width: ${({ width }) => `${width}px`};
  position: relative;
  border: 1px solid ${({ hasError }) => (hasError ? AntdColor.RED.RED_4 : "transparent")};
  .glyphMargin {
    background: ${CustomColor.EDITOR_ERROR_GLYPH};
    width: 5px !important;
  }
`;

const EditorButtons = styled.div`
  position: absolute;
  right: ${AntdToken.SPACING.XS}px;
  color: ${AntdColor.GREY.GREY_2};
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: ${AntdToken.SPACING.XXS}px;
  padding-top: ${AntdToken.SPACING.SM}px;
`;

const EditorButton = styled(Button)`
  color: ${AntdColor.GREY.GREY_2};
`;

const Placeholder = styled.div<{ isEmpty: boolean }>`
  display: ${({ isEmpty }) => (isEmpty ? "block" : "none")};
  position: absolute;
  white-space: pre-wrap;
  top: 0px;
  left: 52px;
  font-size: ${AntdToken.FONT.SIZE}px;
  color: ${AntdColor.GREY.GREY_0}; /* originally #BFBFBF */
  font-family: Consolas, "Courier New", monospace;
  pointer-events: none;
  user-select: none;
  line-height: 1.4;
`;

const ViewerWrapper = styled.div`
  position: relative;
  flex: 1;
  overflow: hidden;
`;

const MapContainer = styled.div<{ isDrawing: boolean }>`
  width: 100%;
  height: 100%;
  cursor: ${({ isDrawing }) => (isDrawing ? "crosshair" : undefined)};
`;

const StyledSearch = styled(Search)`
  z-index: 1;
  position: absolute;
  left: ${AntdToken.SPACING.XS}px;
  top: 15px;
  max-width: 167px;
  .ant-input-outlined {
    height: ${AntdToken.SPACING.LG}px;
    border-color: ${AntdColor.NEUTRAL.BORDER} !important;
    :hover {
      border-color: ${AntdColor.BLUE.BLUE_5} !important;
    }
    :focus-within {
      box-shadow: 0 0 0 2px ${CustomColor.FOCUS_RING_BLUE} !important;
    }
  }
`;

const ViewerButtons = styled.div`
  z-index: 1;
  position: absolute;
  right: ${AntdToken.SPACING.XS}px;
  height: calc(100% - ${AntdToken.SPACING.BASE}px);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  overflow: hidden;
`;

const GeoButtons = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${AntdToken.SPACING.XXS}px;
  padding: 15px 0;
`;

const GeoButton = styled(Button)<{ selected: boolean }>`
  color: ${
    ({ selected }) =>
      selected ? AntdColor.BLUE.BLUE_5 : AntdColor.GREY.GREY_6 /* originally #434343 */
  };
`;

const ZoomButtons = styled.div`
  display: flex;
  flex-direction: column;
  padding: 10px 0;
  button:first-child {
    border-end-start-radius: 0;
    border-end-end-radius: 0;
  }
  button:last-child {
    border-start-start-radius: 0;
    border-start-end-radius: 0;
  }
`;

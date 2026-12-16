/* eslint-disable @typescript-eslint/no-extraneous-class */
import {
  blue,
  cyan,
  geekblue,
  gold,
  green,
  grey,
  lime,
  magenta,
  orange,
  purple,
  red,
  volcano,
  yellow,
} from "@ant-design/colors";

export abstract class AntdColor {
  public static readonly RED = {
    RED_0: red[0], // #fff1f0
    RED_1: red[1], // #ffccc7
    RED_2: red[2], // #ffa39e
    RED_3: red[3], // #ff7875
    RED_4: red[4], // #ff4d4f
    RED_5: red[5], // #f5222d
    RED_6: red[6], // #cf1322
    RED_7: red[7], // #a8071a
    RED_8: red[8], // #820014
    RED_9: red[9], // #5c0011
  };

  public static readonly VOLCANO = {
    VOLCANO_0: volcano[0], // #fff2e8
    VOLCANO_1: volcano[1], // #ffd8bf
    VOLCANO_2: volcano[2], // #ffbb96
    VOLCANO_3: volcano[3], // #ff9c6e
    VOLCANO_4: volcano[4], // #ff7a45
    VOLCANO_5: volcano[5], // #fa541c
    VOLCANO_6: volcano[6], // #d4380d
    VOLCANO_7: volcano[7], // #ad2102
    VOLCANO_8: volcano[8], // #871400
    VOLCANO_9: volcano[9], // #610b00
  };

  public static readonly ORANGE = {
    ORANGE_0: orange[0], // #fff7e6
    ORANGE_1: orange[1], // #ffe7ba
    ORANGE_2: orange[2], // #ffd591
    ORANGE_3: orange[3], // #ffc069
    ORANGE_4: orange[4], // #ffa940
    ORANGE_5: orange[5], // #fa8c16
    ORANGE_6: orange[6], // #d46b08
    ORANGE_7: orange[7], // #ad4e00
    ORANGE_8: orange[8], // #873800
    ORANGE_9: orange[9], // #612500
  };

  public static readonly GOLD = {
    GOLD_0: gold[0], // #fffbe6
    GOLD_1: gold[1], // #fff1b8
    GOLD_2: gold[2], // #ffe58f
    GOLD_3: gold[3], // #ffd666
    GOLD_4: gold[4], // #ffc53d
    GOLD_5: gold[5], // #faad14
    GOLD_6: gold[6], // #d48806
    GOLD_7: gold[7], // #ad6800
    GOLD_8: gold[8], // #874d00
    GOLD_9: gold[9], // #613400
  };

  public static readonly YELLOW = {
    YELLOW_0: yellow[0], // #feffe6
    YELLOW_1: yellow[1], // #ffffb8
    YELLOW_2: yellow[2], // #fffb8f
    YELLOW_3: yellow[3], // #fff566
    YELLOW_4: yellow[4], // #ffec3d
    YELLOW_5: yellow[5], // #fadb14
    YELLOW_6: yellow[6], // #d4b106
    YELLOW_7: yellow[7], // #ad8b00
    YELLOW_8: yellow[8], // #876800
    YELLOW_9: yellow[9], // #614700
  };

  public static readonly LIME = {
    LIME_0: lime[0], // #fcffe6
    LIME_1: lime[1], // #f4ffb8
    LIME_2: lime[2], // #eaff8f
    LIME_3: lime[3], // #d3f261
    LIME_4: lime[4], // #bae637
    LIME_5: lime[5], // #a0d911
    LIME_6: lime[6], // #7cb305
    LIME_7: lime[7], // #5b8c00
    LIME_8: lime[8], // #3f6600
    LIME_9: lime[9], // #254000
  };

  public static readonly GREEN = {
    GREEN_0: green[0], // #f6ffed
    GREEN_1: green[1], // #d9f7be
    GREEN_2: green[2], // #b7eb8f
    GREEN_3: green[3], // #95de64
    GREEN_4: green[4], // #73d13d
    GREEN_5: green[5], // #52c41a
    GREEN_6: green[6], // #389e0d
    GREEN_7: green[7], // #237804
    GREEN_8: green[8], // #135200
    GREEN_9: green[9], // #092b00
  };

  public static readonly CYAN = {
    CYAN_0: cyan[0], // #e6fffb
    CYAN_1: cyan[1], // #b5f5ec
    CYAN_2: cyan[2], // #87e8de
    CYAN_3: cyan[3], // #5cdbd3
    CYAN_4: cyan[4], // #36cfc9
    CYAN_5: cyan[5], // #13c2c2
    CYAN_6: cyan[6], // #08979c
    CYAN_7: cyan[7], // #006d75
    CYAN_8: cyan[8], // #00474f
    CYAN_9: cyan[9], // #002329
  };

  public static readonly BLUE = {
    BLUE_0: blue[0], // #e6f4ff
    BLUE_1: blue[1], // #bae0ff
    BLUE_2: blue[2], // #91caff
    BLUE_3: blue[3], // #69b1ff
    BLUE_4: blue[4], // #4096ff
    BLUE_5: blue[5], // #1677ff
    BLUE_6: blue[6], // #0958d9
    BLUE_7: blue[7], // #003eb3
    BLUE_8: blue[8], // #002c8c
    BLUE_9: blue[9], // #001d66
  };

  public static readonly GEEKBLUE = {
    GEEKBLUE_0: geekblue[0], // #f0f5ff
    GEEKBLUE_1: geekblue[1], // #d6e4ff
    GEEKBLUE_2: geekblue[2], // #adc6ff
    GEEKBLUE_3: geekblue[3], // #85a5ff
    GEEKBLUE_4: geekblue[4], // #597ef7
    GEEKBLUE_5: geekblue[5], // #2f54eb
    GEEKBLUE_6: geekblue[6], // #1d39c4
    GEEKBLUE_7: geekblue[7], // #10239e
    GEEKBLUE_8: geekblue[8], // #061178
    GEEKBLUE_9: geekblue[9], // #030852
  };

  public static readonly PURPLE = {
    PURPLE_0: purple[0], // #f9f0ff
    PURPLE_1: purple[1], // #efdbff
    PURPLE_2: purple[2], // #d3adf7
    PURPLE_3: purple[3], // #b37feb
    PURPLE_4: purple[4], // #9254de
    PURPLE_5: purple[5], // #722ed1
    PURPLE_6: purple[6], // #531dab
    PURPLE_7: purple[7], // #391085
    PURPLE_8: purple[8], // #22075e
    PURPLE_9: purple[9], // #120338
  };

  public static readonly MAGENTA = {
    MAGENTA_0: magenta[0], // #fff0f6
    MAGENTA_1: magenta[1], // #ffd6e7
    MAGENTA_2: magenta[2], // #ffadd2
    MAGENTA_3: magenta[3], // #ff85c0
    MAGENTA_4: magenta[4], // #f759ab
    MAGENTA_5: magenta[5], // #eb2f96
    MAGENTA_6: magenta[6], // #c41d7f
    MAGENTA_7: magenta[7], // #9e1068
    MAGENTA_8: magenta[8], // #780650
    MAGENTA_9: magenta[9], // #520339
  };

  public static readonly GREY = {
    GREY_0: grey[0], // #a6a6a6
    GREY_1: grey[1], // #999999
    GREY_2: grey[2], // #8c8c8c
    GREY_3: grey[3], // #808080
    GREY_4: grey[4], // #737373
    GREY_5: grey[5], // #666666
    GREY_6: grey[6], // #404040
    GREY_7: grey[7], // #1a1a1a
    GREY_8: grey[8], // #000000
    GREY_9: grey[9], // #000000
  };

  public static readonly NEUTRAL = {
    // --- Backgrounds ---
    /** theme.useToken(): colorBgContainer / colorBgBase */
    BG_WHITE: "#ffffff",
    /** theme.useToken(): ~table/card background */
    BG_ELEVATED: "#fafafa",
    /** theme.useToken(): colorBgLayout */
    BG_LAYOUT: "#f5f5f5",
    /** antd v4 layout background */
    BG_LAYOUT_V4: "#f0f2f5",
    /** theme.useToken(): colorBgSpotlight — tooltip background, rgba(0,0,0,0.85) */
    BG_SPOTLIGHT: "rgba(0, 0, 0, 0.85)",

    // --- Borders ---
    /** theme.useToken(): colorBorder */
    BORDER: "#d9d9d9",
    /** theme.useToken(): colorBorderSecondary / colorSplit */
    BORDER_SECONDARY: "#f0f0f0",
    /** theme.useToken(): colorSplit — rgba(5,5,5,0.06) */
    BORDER_SPLIT: "rgba(5, 5, 5, 0.06)",

    // --- Text (black + alpha) ---
    /** theme.useToken(): colorText — antd v4=rgba(0,0,0,0.85), v5=rgba(0,0,0,0.88) */
    TEXT: "#000000d9",
    /** theme.useToken(): colorTextTertiary — rgba(0,0,0,0.45) */
    TEXT_TERTIARY: "#00000073",
    /** theme.useToken(): colorTextQuaternary — rgba(0,0,0,0.25) */
    TEXT_QUATERNARY: "#00000040",
    /** theme.useToken(): colorText (antd v5) — rgba(0,0,0,0.88) */
    TEXT_V5: "#000000e0",

    // --- Fills / Shadows ---
    /** theme.useToken(): colorFill — rgba(0,0,0,0.15) */
    FILL: "#00000026",
    /** theme.useToken(): colorFillTertiary — rgba(0,0,0,0.04) */
    FILL_TERTIARY: "rgba(0, 0, 0, 0.04)",
    /** theme.useToken(): ~colorFillQuaternary — rgba(0,0,0,~0.03) */
    FILL_QUATERNARY: "#00000008",
  };
}

export abstract class CustomColor {
  /** Custom avatar background for non-anonymous users */
  public static readonly AVATAR_BG = "#ececec";
  /** Editor glyph margin error indicator */
  public static readonly EDITOR_ERROR_GLYPH = "#ecabbb";
  /** Blue focus ring with alpha */
  public static readonly FOCUS_RING_BLUE = "rgba(5, 145, 255, 0.1)";
  /** Subtle border — rgba(0,0,0,~0.03) */
  public static readonly BORDER_SUBTLE = "rgba(0, 0, 0, 0.03)";

  // --- Dark Header Theme ---
  /** Header background */
  public static readonly HEADER_BG = "#1d1d1d";
  /** Header text / icon color on dark bg */
  public static readonly HEADER_TEXT = "#dbdbdb";
  /** Header logo accent color */
  public static readonly LOGO_COLOR = "#df3013";
  /** Header dropdown divider on dark bg */
  public static readonly HEADER_DIVIDER = "#303030";
  /** Sidebar trigger text color */
  public static readonly SIDEBAR_TEXT = "#002140";

  // --- Misc UI ---
  /** Light border (#dddddd) for markdown/license containers */
  public static readonly BORDER_LIGHT = "#ddd";
  /** Subtle background tint */
  public static readonly BG_SUBTLE = "#f8f8f8";
  /** Muted secondary text */
  public static readonly TEXT_MUTED = "#9a9a9a";
  /** Disabled / collapsed menu text */
  public static readonly TEXT_DISABLED = "#c4c4c4";
  /** Muted icon color */
  public static readonly ICON_MUTED = "#b8b8b8";

  // --- App Launcher (product logo plates) ---
  /** Visualizer logo plate background */
  public static readonly PRODUCT_LOGO_BG_VISUALIZER = "#fcf4f4";
  /** CMS logo plate background */
  public static readonly PRODUCT_LOGO_BG_CMS = "#fffce7";
  /** Flow logo plate background */
  public static readonly PRODUCT_LOGO_BG_FLOW = "#f4fcf5";
  /** Navara logo plate background */
  public static readonly PRODUCT_LOGO_BG_NAVARA = "#e8f4f7";
  /** "Early access" tag background */
  public static readonly EARLY_ACCESS_TAG_BG = "#d6ffe6";
  /** "Early access" tag text */
  public static readonly EARLY_ACCESS_TAG_TEXT = "#067533";
}

export abstract class AntdToken {
  // --- Font Size (antd v5 defaults) ---
  public static readonly FONT = {
    /** token.fontSizeSM — 12px */
    SIZE_SM: 12,
    /** token.fontSize — 14px (antd base) */
    SIZE: 14,
    /** token.fontSizeLG — 16px */
    SIZE_LG: 16,
    /** token.fontSizeXL — 20px */
    SIZE_XL: 20,
    /** token.fontSizeHeading3 — 24px */
    SIZE_HEADING_3: 24,
  };

  // --- Border Radius (antd v5 defaults) ---
  public static readonly RADIUS = {
    /** token.borderRadiusXS — 2px */
    XS: 2,
    /** token.borderRadiusSM — 4px */
    SM: 4,
    /** token.borderRadius — 6px */
    BASE: 6,
    /** token.borderRadiusLG — 8px */
    LG: 8,
  };

  // --- Line Height (antd v5 defaults, px values) ---
  public static readonly LINE_HEIGHT = {
    /** 12px font → 20px line-height (token.lineHeightSM context) */
    SM: 20,
    /** 14px font → 22px line-height (token.lineHeight context) */
    BASE: 22,
    /** 16px font → 24px line-height (token.lineHeightLG context) */
    LG: 24,
  };

  // --- Box Shadow (antd v5 defaults) ---
  public static readonly SHADOW = {
    /** token.boxShadow — elevation 1 */
    BASE: "0 1px 2px -2px rgba(0, 0, 0, 0.16), 0 3px 6px 0 rgba(0, 0, 0, 0.12), 0 5px 12px 4px rgba(0, 0, 0, 0.09)",
    /** token.boxShadowSecondary — elevation 2 */
    SECONDARY:
      "0 3px 6px -4px rgba(0, 0, 0, 0.12), 0 6px 16px 0 rgba(0, 0, 0, 0.08), 0 9px 28px 8px rgba(0, 0, 0, 0.05)",
  };

  // --- Font Weight ---
  public static readonly FONT_WEIGHT = {
    /** CSS normal — 400 */
    NORMAL: 400,
    /** Medium weight — 500 */
    MEDIUM: 500,
    /** token.fontWeightStrong — 600 */
    STRONG: 600,
    /** CSS bold — 700 */
    BOLD: 700,
  };

  // --- Spacing (antd v5 defaults) ---
  public static readonly SPACING = {
    /** token.paddingXXS / marginXXS — 4px */
    XXS: 4,
    /** token.paddingXS / marginXS — 8px */
    XS: 8,
    /** token.paddingSM / marginSM — 12px */
    SM: 12,
    /** token.padding / margin — 16px */
    BASE: 16,
    /** token.paddingMD / marginMD — 20px */
    MD: 20,
    /** token.paddingLG / marginLG — 24px */
    LG: 24,
    /** token.paddingXL / marginXL — 32px */
    XL: 32,
  };
}

export abstract class CustomToken {
  // --- Modal Viewport Sizes ---
  public static readonly MODAL = {
    /** Modal width — 50vw */
    WIDTH_MD: "50vw",
    /** Modal width — 70vw */
    WIDTH_LG: "70vw",
    /** Modal width — 90vw (near full-screen) */
    WIDTH_XL: "90vw",
    /** Modal body height — 50vh */
    HEIGHT_MD: "50vh",
    /** Modal body height — 70vh */
    HEIGHT_LG: "70vh",
    /** Modal body height — 90vh (near full-screen) */
    HEIGHT_XL: "90vh",
  };
}

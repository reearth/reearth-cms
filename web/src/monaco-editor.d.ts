// Node10 module resolution ignores the `exports` map that monaco-editor uses to publish its types.
declare module "monaco-editor" {
  export * from "monaco-editor/esm/vs/index";
}

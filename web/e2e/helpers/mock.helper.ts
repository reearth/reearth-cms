export function getId() {
  return Math.ceil(Math.random() * (100000 - 10000) + 10000).toString();
}

/**
 * Generate Specific Length Array with Number
 * @function generateArray
 * @param {number} arrayLength
 * @returns {string[]}
 */
export function generateArray(arrayLength: number): string[] {
  return Array.from(Array(arrayLength).fill(""));
}

export function getMultipleProjects() {
  const A_CHAR_CODE = "a".charCodeAt(0);
  const PAGE_SIZE = 10;
  const NAME_SEPARATOR = "--";
  // One id shared by every project of the run, so a search for it lists exactly these projects.
  const RUN_ID = `${getId()}${Date.now().toString(36)}`;
  const PROJECTS = generateArray(12).map((_, index) => {
    const letter = String.fromCharCode(A_CHAR_CODE + index);
    return { name: letter + NAME_SEPARATOR + RUN_ID, alias: `e2e-${letter}-${RUN_ID}` };
  });
  const PROJECT_ID_LIST = PROJECTS.map(({ name }) => name);
  const FIRST_PAGE_PROJECTS = PROJECT_ID_LIST.slice(PROJECT_ID_LIST.length - PAGE_SIZE);
  const SECOND_PAGE_PROJECTS = PROJECT_ID_LIST.slice(0, PROJECT_ID_LIST.length - PAGE_SIZE);

  return {
    RUN_ID,
    PAGE_SIZE,
    PROJECTS,
    PROJECT_ID_LIST,
    FIRST_PAGE_PROJECTS,
    SECOND_PAGE_PROJECTS,
    NAME_SEPARATOR,
  };
}

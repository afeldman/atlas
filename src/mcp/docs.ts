import { parse } from "https://deno.land/std@0.208.0/path/mod.ts";

export interface FileDocumentation {
  path: string;
  description: string;
  functions: Array<{ name: string; description: string; signature: string }>;
  classes: Array<{ name: string; description: string }>;
  exports: string[];
}

export interface ProjectDocumentation {
  timestamp: string;
  projectRoot: string;
  totalFiles: number;
  files: FileDocumentation[];
}

async function readFileContent(path: string): Promise<string> {
  try {
    return await Deno.readTextFile(path);
  } catch {
    return "";
  }
}

function extractJSDocComment(content: string, startLine: number): string | null {
  const lines = content.split("\n");
  if (startLine <= 0) return null;

  let comment = "";
  for (let i = startLine - 1; i >= 0; i--) {
    const line = lines[i].trim();
    if (line.startsWith("*/")) {
      // Found end of JSDoc
      for (let j = i; j >= 0; j--) {
        comment = lines[j] + "\n" + comment;
        if (lines[j].includes("/*")) {
          return comment.trim();
        }
      }
      return comment.trim();
    }
    if (line.startsWith("*") || line === "") {
      comment = lines[i] + "\n" + comment;
    } else if (!line.startsWith("*")) {
      break;
    }
  }

  return null;
}

function extractFunctions(content: string, fileName: string): FileDocumentation["functions"] {
  const functions: FileDocumentation["functions"] = [];

  // Match: function name(...) { or const name = (...) => {
  const funcRegex =
    /(?:^|\n)\s*(?:async\s+)?(?:function|const|export\s+(?:const|function|async\s+function))\s+(\w+)\s*(?:<[^>]+>)?\s*\(?([^)]*)\)?/gm;

  let match;
  while ((match = funcRegex.exec(content)) !== null) {
    const name = match[1];
    const params = match[2].split(",").map((p) => p.trim()).join(", ");
    const lineNum = content.substring(0, match.index).split("\n").length;

    const jsDoc = extractJSDocComment(content, lineNum);
    const description = jsDoc ? extractDescription(jsDoc) : `Function ${name}`;

    functions.push({
      name,
      description,
      signature: `${name}(${params})`,
    });
  }

  return functions;
}

function extractClasses(content: string): FileDocumentation["classes"] {
  const classes: FileDocumentation["classes"] = [];

  const classRegex = /(?:^|\n)\s*(?:export\s+)?class\s+(\w+)(?:\s+extends\s+(\w+))?\s*\{/gm;

  let match;
  while ((match = classRegex.exec(content)) !== null) {
    const name = match[1];
    const lineNum = content.substring(0, match.index).split("\n").length;
    const jsDoc = extractJSDocComment(content, lineNum);
    const description = jsDoc ? extractDescription(jsDoc) : `Class ${name}`;

    classes.push({ name, description });
  }

  return classes;
}

function extractExports(content: string): string[] {
  const exports: string[] = [];

  // export { name }
  const namedExportsRegex = /export\s*\{\s*([^}]+)\s*\}/gm;
  let match;
  while ((match = namedExportsRegex.exec(content)) !== null) {
    const names = match[1].split(",").map((n) => n.trim().split(" as ")[0]);
    exports.push(...names);
  }

  // export const/function/class/interface/type name
  const directExportRegex = /export\s+(?:const|function|class|interface|type|async\s+function)\s+(\w+)/gm;
  while ((match = directExportRegex.exec(content)) !== null) {
    exports.push(match[1]);
  }

  return Array.from(new Set(exports));
}

function extractDescription(jsDoc: string): string {
  // Extract first line of description (before @param or other tags)
  const lines = jsDoc.split("\n");
  for (const line of lines) {
    const cleaned = line.replace(/^\s*\*+\s*/, "").trim();
    if (cleaned && !cleaned.startsWith("@")) {
      return cleaned;
    }
  }
  return "";
}

function isCodeFile(path: string): boolean {
  const codeExts = [".ts", ".js", ".tsx", ".jsx", ".py"];
  const ext = parse(path).ext.toLowerCase();
  return codeExts.includes(ext);
}

async function walkDirectory(
  dir: string,
  ignorePatterns: string[] = [
    "node_modules",
    "dist",
    "build",
    ".git",
    "target",
    "__pycache__",
  ],
): Promise<string[]> {
  const files: string[] = [];

  try {
    for await (const entry of Deno.readDir(dir)) {
      const fullPath = `${dir}/${entry.name}`;

      // Check ignore patterns
      if (ignorePatterns.some((p) => fullPath.includes(p))) {
        continue;
      }

      if (entry.isFile && isCodeFile(entry.name)) {
        files.push(fullPath);
      } else if (entry.isDirectory && entry.name !== ".") {
        const subFiles = await walkDirectory(fullPath, ignorePatterns);
        files.push(...subFiles);
      }
    }
  } catch {
    // Directory doesn't exist or can't be read
  }

  return files;
}

export async function generateProjectDocumentation(
  projectRoot: string,
): Promise<ProjectDocumentation> {
  const files: FileDocumentation[] = [];
  const sourceFiles = await walkDirectory(projectRoot);

  for (const filePath of sourceFiles) {
    const content = await readFileContent(filePath);
    if (!content) continue;

    const relativePath = filePath.replace(projectRoot + "/", "");

    files.push({
      path: relativePath,
      description: `Source file: ${relativePath}`,
      functions: extractFunctions(content, filePath),
      classes: extractClasses(content),
      exports: extractExports(content),
    });
  }

  return {
    timestamp: new Date().toISOString(),
    projectRoot,
    totalFiles: files.length,
    files,
  };
}

export function formatProjectDocumentation(
  docs: ProjectDocumentation,
): string {
  let output = `# Project Documentation\n\n`;
  output += `Generated: ${docs.timestamp}\n`;
  output += `Total Files Documented: ${docs.totalFiles}\n\n`;

  output += `## Files\n\n`;

  for (const file of docs.files) {
    output += `### ${file.path}\n\n`;

    if (file.exports.length > 0) {
      output += `**Exports:** ${file.exports.join(", ")}\n\n`;
    }

    if (file.functions.length > 0) {
      output += `#### Functions\n\n`;
      for (const func of file.functions) {
        output += `- **${func.signature}** — ${func.description}\n`;
      }
      output += "\n";
    }

    if (file.classes.length > 0) {
      output += `#### Classes\n\n`;
      for (const cls of file.classes) {
        output += `- **${cls.name}** — ${cls.description}\n`;
      }
      output += "\n";
    }
  }

  return output;
}

export async function autoDocumentProject(projectRoot: string): Promise<string> {
  const docs = await generateProjectDocumentation(projectRoot);
  return formatProjectDocumentation(docs);
}

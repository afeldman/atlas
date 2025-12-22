/**
 * Obsidian Vault Integration
 * Save notes to Obsidian vault with proper formatting
 */

export interface ObsidianNote {
  title: string;
  content: string;
  folder?: string;
  tags?: string[];
  created?: Date;
}

export class ObsidianVault {
  private vaultPath: string;

  constructor(vaultPath: string) {
    this.vaultPath = vaultPath;
  }

  async saveNote(note: ObsidianNote): Promise<string> {
    const folder = note.folder || "Dev-Explain";
    const dir = `${this.vaultPath}/${folder}`;

    try {
      await Deno.mkdir(dir, { recursive: true });
    } catch {
      // Directory already exists
    }

    const timestamp = new Date().toISOString().replace(/[:.]/g, "-").slice(0, -5);
    const filename = `${timestamp}-${this.sanitizeFilename(note.title)}.md`;
    const filepath = `${dir}/${filename}`;

    const frontmatter = this.generateFrontmatter(note);
    const markdown = `${frontmatter}

${note.content}
`;

    await Deno.writeTextFile(filepath, markdown);
    return filepath;
  }

  async queryVault(query: string): Promise<string[]> {
    const results: string[] = [];
    
    for await (const entry of Deno.readDir(this.vaultPath)) {
      if (entry.isFile && entry.name.endsWith(".md")) {
        try {
          const content = await Deno.readTextFile(
            `${this.vaultPath}/${entry.name}`
          );
          if (content.toLowerCase().includes(query.toLowerCase())) {
            results.push(content);
          }
        } catch {
          // Skip files that can't be read
        }
      }
    }
    
    return results;
  }

  private generateFrontmatter(note: ObsidianNote): string {
    const lines = [
      "---",
      `title: ${note.title}`,
      `created: ${(note.created || new Date()).toISOString()}`,
    ];

    if (note.tags && note.tags.length > 0) {
      lines.push(`tags: [${note.tags.map(t => `"${t}"`).join(", ")}]`);
    }

    lines.push("---");
    return lines.join("\n");
  }

  private sanitizeFilename(filename: string): string {
    return filename
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "")
      .slice(0, 50);
  }
}

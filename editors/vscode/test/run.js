// A check of the extension inside a real VS Code. It opens a file of a yamldom
// Project that has one typo and asks VS Code for what the extension provides.
//
// Run it with VS Code's own test switches, from the repository root:
//
//   code --extensionDevelopmentPath=editors/vscode \
//        --extensionTestsPath=editors/vscode/test/run.js <project folder>
//
// YAMLDOM_TEST_FILE names the file to open, YAMLDOM_TEST_OUT where to write
// what was found. The Project's index.yaml must use `titel:` in place of
// `title:` on one use.

const vscode = require("vscode");
const fs = require("fs");

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function until(what, read, ok) {
  for (let i = 0; i < 150; i++) {
    const value = await read();
    if (ok(value)) return value;
    await sleep(200);
  }
  throw new Error("timed out waiting for " + what);
}

exports.run = async function () {
  const out = process.env.YAMLDOM_TEST_OUT;
  const found = {};
  try {
    const uri = vscode.Uri.file(process.env.YAMLDOM_TEST_FILE);
    const doc = await vscode.workspace.openTextDocument(uri);
    await vscode.window.showTextDocument(doc);
    found.language = doc.languageId;

    // Problems.
    const problems = await until("Problems", () => vscode.languages.getDiagnostics(uri), (d) => d.length > 0);
    found.problems = problems.map((d) => ({
      message: d.message,
      line: d.range.start.line,
      from: d.range.start.character,
      to: d.range.end.character,
      severity: d.severity,
      source: d.source,
    }));
    const typo = problems[0];

    // The quick fix for the typo.
    const actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", uri, typo.range);
    found.actions = (actions || []).map((a) => a.title);

    // Hover and go to definition on the use two lines above the typo.
    const text = doc.getText().split("\n");
    let useLine = typo.range.start.line - 1;
    while (useLine > 0 && !/^\s*- \w/.test(text[useLine])) useLine--;
    const usePos = new vscode.Position(useLine, text[useLine].indexOf("- ") + 3);
    const hovers = await vscode.commands.executeCommand("vscode.executeHoverProvider", uri, usePos);
    found.hover = (hovers || []).map((h) => h.contents.map((c) => c.value || String(c)).join("\n")).join("\n---\n");
    const defs = await vscode.commands.executeCommand("vscode.executeDefinitionProvider", uri, usePos);
    found.definition = (defs || []).map((d) => (d.uri || d.targetUri).fsPath);

    // Completion beneath the use, on a new and still empty line.
    const indent = " ".repeat(typo.range.start.character);
    const edit = new vscode.WorkspaceEdit();
    edit.insert(uri, new vscode.Position(typo.range.start.line + 1, 0), indent + "\n");
    await vscode.workspace.applyEdit(edit);
    const list = await vscode.commands.executeCommand(
      "vscode.executeCompletionItemProvider",
      uri,
      new vscode.Position(typo.range.start.line + 1, indent.length)
    );
    found.completion = (list ? list.items : []).map((i) => ({
      label: typeof i.label === "string" ? i.label : i.label.label,
      detail: i.detail,
    }));

    // Applying the fix clears the Problem without saving.
    const fix = (actions || []).find((a) => a.edit);
    if (fix) {
      await vscode.workspace.applyEdit(fix.edit);
      const left = await until("the Problem to clear", () => vscode.languages.getDiagnostics(uri), (d) => d.length === 0);
      found.clearedAfterFix = left.length === 0;
      found.lineAfterFix = doc.lineAt(typo.range.start.line).text;
    }
    found.unsaved = doc.isDirty;
  } catch (error) {
    found.error = String(error && error.stack ? error.stack : error);
  }
  if (out) fs.writeFileSync(out, JSON.stringify(found, null, 2));
  if (found.error) throw new Error(found.error);
};

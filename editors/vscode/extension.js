// The yamldom extension is a thin wrapper: it starts `yamldom lsp`, the
// language server built into the yamldom program, and lets VS Code talk to it.
// Everything it shows comes from that program, so the editor and a build can
// never disagree. It bundles no compiler of its own.

const vscode = require("vscode");
const { execFile } = require("child_process");
const { LanguageClient } = require("vscode-languageclient/node");

const INSTALL_URL = "https://github.com/rufreakde/yaml-dom#install";

/** @type {LanguageClient | undefined} */
let client;

function program() {
  return vscode.workspace.getConfiguration("yamldom").get("path") || "yamldom";
}

// available checks that the program can be started, and that it is recent
// enough to have the language server.
function available(command) {
  return new Promise((resolve) => {
    execFile(command, ["version"], { windowsHide: true }, (error, stdout) => {
      resolve(error ? null : String(stdout).trim());
    });
  });
}

async function start() {
  const command = program();
  if (!(await available(command))) {
    const choice = await vscode.window.showErrorMessage(
      `yamldom: the program "${command}" was not found. Install yamldom, or set "yamldom.path" to where it is.`,
      "How to install",
      "Open settings"
    );
    if (choice === "How to install") {
      vscode.env.openExternal(vscode.Uri.parse(INSTALL_URL));
    } else if (choice === "Open settings") {
      vscode.commands.executeCommand("workbench.action.openSettings", "yamldom.path");
    }
    return;
  }
  client = new LanguageClient(
    "yamldom",
    "yamldom",
    { command, args: ["lsp"] },
    {
      // Files stay plain YAML. The server itself leaves alone every file that
      // is not inside a yamldom Project.
      documentSelector: [{ scheme: "file", language: "yaml" }],
    }
  );
  try {
    await client.start();
  } catch (error) {
    client = undefined;
    vscode.window.showErrorMessage(
      `yamldom: the language server did not start. "${command} lsp" needs yamldom 0.1 or newer. ${error}`
    );
  }
}

async function stop() {
  const running = client;
  client = undefined;
  if (running) {
    await running.stop();
  }
}

async function activate(context) {
  context.subscriptions.push(
    vscode.commands.registerCommand("yamldom.restart", async () => {
      await stop();
      await start();
    }),
    vscode.workspace.onDidChangeConfiguration(async (event) => {
      if (event.affectsConfiguration("yamldom.path")) {
        await stop();
        await start();
      }
    })
  );
  await start();
}

function deactivate() {
  return stop();
}

module.exports = { activate, deactivate };

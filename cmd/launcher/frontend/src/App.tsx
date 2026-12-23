import { useState } from "react";

import {
  GetCatalog,
  GetSettings,
  GetState,
} from "../bindings/github.com/MeguruMacabre/eclyps-pack/cmd/launcher/desktopservice";

export default function App() {
  const [output, setOutput] = useState("");
  const [busy, setBusy] = useState(false);

  async function checkBackend() {
    setBusy(true);

    try {
      const settings = await GetSettings();
      const catalog = await GetCatalog();
      const state = await GetState();

      setOutput(
          JSON.stringify(
              { settings, catalog, state },
              null,
              2,
          ),
      );
    } catch (error) {
      setOutput(String(error));
    } finally {
      setBusy(false);
    }
  }

  return (
      <main style={{ padding: 32, textAlign: "left" }}>
        <h1>ECLYPS PACK</h1>

        <button onClick={checkBackend} disabled={busy}>
          {busy ? "Подключение..." : "Проверить backend"}
        </button>

        <pre
            style={{
              whiteSpace: "pre-wrap",
              overflowWrap: "anywhere",
            }}
        >
                {output}
            </pre>
      </main>
  );
}
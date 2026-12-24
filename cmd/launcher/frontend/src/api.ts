import type { Capture } from "./Panorama";
import { Call } from "@wailsio/runtime";

export type Settings = {
  username: string;
  ram_gib: number;
  gc: "g1" | "zgc";
  jvm_args: string[];
  repository_url: string;
  local_repository_url: string;
};
export type FileEntry = { path: string; size: number; sha256: string };
export type Metadata = {
  id: string;
  platform?: string;
  name: string;
  version: string;
  minecraft_version: string;
  loader: string;
  loader_version: string;
  java_major: number;
  icon?: FileEntry;
  cover?: FileEntry;
};
export type Pack = {
  Remote: {
    metadata: Metadata;
    file_count: number;
    pack_size: number;
    prepared: boolean;
  };
  InstalledVersion: string;
  Status:
    "not_installed" | "installed" | "update_available" | "repair_required" | "unpublished";
  Problem: string;
  Compatible: boolean;
};
export type Catalog = {
  Items: Pack[];
  URL: string;
  Local: boolean;
  Online: boolean;
  Problem: string;
};
export type Preferences = {
  Settings: Settings;
  TotalRAM: number;
  RecommendedRAM: number;
  DefaultRepositoryURL: string;
  DefaultLocalRepositoryURL: string;
  Version: string;
  UpdaterConfigured: boolean;
};
export type Progress = {
  Stage: string;
  File: string;
  Processed: number;
  Total: number;
  DownloadedBytes: number;
  TotalBytes: number;
  StepCurrent: number;
  StepTotal: number;
  Detail: string;
};
export type State = {
  Core: {
    Operation: string;
    PackID: string;
    Game: {
      PackID: string;
      Running: boolean;
      PID: number;
      ExitCode: number;
      Error: string;
    };
  };
  Busy: string;
  Progress: Progress;
};
export type JavaStatus = {
  Installed: boolean;
  Present: boolean;
  Version: string;
  Architecture: string;
  Latest: string;
  UpdateAvailable: boolean;
  Checked: boolean;
  Problem: string;
  CheckProblem: string;
};
export type VerifyResult = {
  Total: number;
  Valid: number;
  Missing: FileEntry[] | null;
  Modified: FileEntry[] | null;
};
export type ActionResult = {
  Message: string;
  Verification: VerifyResult | null;
};
export type Action =
  | "install"
  | "update"
  | "verify"
  | "repair"
  | "repair_game"
  | "reinstall"
  | "delete"
  | "play";

function call<T>(name: string, ...args: unknown[]): Promise<T> {
  return Call.ByName(`main.DesktopService.${name}`, ...args) as Promise<T>;
}

export const api = {
  defaultCover: () => call<string>("GetDefaultCover"),
  setDefaultCover: (value:string) => call<void>("SetDefaultCover",value),
  preferences: () => call<Preferences>("GetPreferences"),
  save: (s: Settings) => call<void>("SaveSettings", s),
  catalog: () => call<Catalog>("GetCatalog"),
  state: () => call<State>("GetState"),
  action: (action: Action, id: string) =>
    call<ActionResult>("RunAction", action, id),
  cancel: () => call<boolean>("Cancel"),
  folder: (id: string) => call<void>("OpenFolder", id),
  java: (check = false) => call<JavaStatus>("GetJava", 21, check),
  javaAction: (action: "install" | "delete") =>
    call<JavaStatus>("JavaAction", action, 21),
  artwork: (entry: FileEntry) => call<string>("GetArtwork", entry),
  panorama: (id: string) => call<Capture>("GetPanoramaFaces", id),
  stop: () => call<void>("StopGame"),
  fit: () => call<void>("ToggleFit"),
  checkLauncher: () => call<string>("CheckLauncherUpdate"),
  updateLauncher: () => call<void>("InstallLauncherUpdate"),
  restartLauncher: () => call<void>("RestartLauncher"),
};

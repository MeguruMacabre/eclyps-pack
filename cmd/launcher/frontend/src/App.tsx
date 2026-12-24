import { useCallback, useEffect, useRef, useState } from "react";
import { Window } from "@wailsio/runtime";
import {
  api,
  type Action,
  type Catalog,
  type FileEntry,
  type JavaStatus,
  type Preferences,
  type Settings,
  type State,
  type VerifyResult,
} from "./api";
import "./app.css";
import { Panorama, type Capture } from "./Panorama";

const design = "/design/";
const artCache = new Map<string, Promise<string>>();
function Art({
  entry,
  fallback,
  className,
  alt = "",
}: {
  entry?: FileEntry;
  fallback?: string;
  className?: string;
  alt?: string;
}) {
  const [src, setSrc] = useState(fallback || "");
  useEffect(() => {
    let live = true;
    setSrc(fallback || "");
    if (entry) {
      let task = artCache.get(entry.sha256);
      if (!task) {
        task = api.artwork(entry);
        artCache.set(entry.sha256, task);
        task.catch(() => artCache.delete(entry.sha256));
      }
      task
        .then((v) => {
          if (live) setSrc(v);
        })
        .catch(() => {});
    }
    return () => {
      live = false;
    };
  }, [entry?.sha256, fallback]);
  return src ? (
    <img className={className} src={src} alt={alt} draggable={false} />
  ) : (
    <div className={`${className || ""} art-empty`} />
  );
}
function Img({ name, className }: { name: string; className?: string }) {
  return (
    <img
      className={className}
      src={`${design}${name}.svg`}
      aria-hidden="true"
      draggable={false}
    />
  );
}
function Logo() {
  return (
    <span className="logo" aria-hidden="true">
      {[
        "imgLogo",
        "imgVector",
        "imgGroup",
        "imgGroup1",
        "imgVector1",
        "imgVector2",
        "imgVector3",
        "imgGroup2",
      ].map((name) => (
        <Img key={name} name={name} className={name} />
      ))}
    </span>
  );
}
function Gear() {
  return (
    <span className="gear">
      <Img name="imgVector4" />
      <Img name="imgVector5" />
    </span>
  );
}
function CloseIcon() {
  return (
    <span className="close-icon">
      <Img name="imgVector7" />
      <Img name="imgVector8" />
    </span>
  );
}
function LineIcon({ name, size = 20 }: { name: string; size?: number }) {
  const paths: Record<string, string> = {
    user: "M20 21v-2a7 7 0 0 0-7-7h-2a7 7 0 0 0-7 7v2M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8",
    stop: "M6 6h12v12H6z",
    play: "M8 4l13 8-13 8z",
    close: "M6 6l12 12M18 6 6 18",
    download: "M12 3v12m-5-5 5 5 5-5M4 17v4h16v-4",
    reload: "M20 11a8 8 0 1 0-2 6M20 4v7h-7",
    check: "m5 12 4 4 10-10",
    trash: "M4 7h16M9 7V4h6v3M7 7l1 14h8l1-14M10 10v7m4-7v7",
    image: "M4 4h16v16H4zM4 16l5-5 4 4 3-3 4 4M15 8h.01",
    panorama: "M3 5q9 3 18 0v14q-9-3-18 0zM3 15l6-5 4 4 4-2 4 3",
  };
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={paths[name]} />
    </svg>
  );
}
function errorText(e: unknown) {
  return e instanceof Error
    ? e.message
    : typeof e === "string"
      ? e
      : JSON.stringify(e);
}
const stageNames: Record<string, string> = {
  manifest: "Получение манифеста",
  java: "Установка Java",
  game: "Установка Minecraft",
  downloading: "Загрузка файлов",
  completed: "Готово",
  saving: "Сохранение",
  install: "Подготовка",
  update: "Подготовка обновления",
  verify: "Проверка",
  verifying: "Проверка файлов",
  repairing: "Восстановление",
  applying: "Применение",
  preserving: "Сохранение миров",
  replacing: "Замена сборки",
  prepared: "Подготовлено",
  play: "Запуск игры",
  delete: "Удаление",
  reinstall: "Переустановка",
  repair_game: "Восстановление игры",
  install_java: "Установка Java",
  delete_java: "Удаление Java",
  checking_launcher: "Проверка лаунчера",
  updating_launcher: "Обновление лаунчера",
  restarting_launcher: "Перезапуск",
};
const emptyCatalog: Catalog = {
  Items: [],
  Online: false,
  URL: "",
  Local: false,
  Problem: "",
};
const actionLabels: Record<Action, string> = {
  install: "УСТАНОВИТЬ",
  update: "ОБНОВИТЬ",
  verify: "ПРОВЕРИТЬ",
  repair: "ВОССТАНОВИТЬ",
  repair_game: "ВОССТАНОВИТЬ ИГРУ",
  reinstall: "ПЕРЕУСТАНОВИТЬ",
  delete: "УДАЛИТЬ",
  play: "ИГРАТЬ",
};
type Confirm = {
  title: string;
  description: string;
  label: string;
  run: () => void;
  danger?: boolean;
};

export default function App() {
  const [prefs, setPrefs] = useState<Preferences>();
  const [defaultCover,setDefaultCover]=useState(design+"imgContent.png");
  const [catalog, setCatalog] = useState<Catalog>(emptyCatalog);
  const [selected, setSelected] = useState("");
  const [state, setState] = useState<State>();
  const [working, setWorking] = useState("");
  const [loading, setLoading] = useState(true);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [java, setJava] = useState<JavaStatus>();
  const [javaError, setJavaError] = useState(false);
  const [javaBusy, setJavaBusy] = useState(false);
  const javaStartup = useRef(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const [options, setOptions] = useState(false);
  const [notice, setNotice] = useState("");
  const [availableUpdate,setAvailableUpdate]=useState("");
  const [updateReady,setUpdateReady]=useState(false);
  const [error, setError] = useState("");
  const [confirm, setConfirm] = useState<Confirm>();
  const [verification, setVerification] = useState<{
    id: string;
    data: VerifyResult;
  }>();
  const [panorama, setPanorama] = useState<Capture>();
  const [panoramaOn, setPanoramaOn] = useState(false);
  const [launchWanted, setLaunchWanted] = useState(false);
  const [nickname, setNickname] = useState("");
  const refreshing = useRef(false),
    busyRef = useRef(false);
  const pack = catalog.Items?.find((p) => p.Remote.metadata.id === selected);
  const meta = pack?.Remote.metadata;
  const running = state?.Core.Game.Running || false;
  const busy = Boolean(
    working || javaBusy ||
    state?.Busy ||
    (state?.Core.Operation && state.Core.Operation !== "catalog"),
  );
  const blocked = busy || running;
  const refresh = useCallback(async (reset = false) => {
    if (refreshing.current) return;
    refreshing.current = true;
    try {
      const c = await api.catalog();
      c.Items = c.Items || [];
      setCatalog(c);
      setSelected((old) =>
        !reset && c.Items.some((p) => p.Remote.metadata.id === old)
          ? old
          : c.Items[0]?.Remote.metadata.id || "",
      );
    } catch (e) {
      if(!String(e).includes("operation in progress")){setError(errorText(e));setCatalog((c) => ({ ...c, Online: false }));}
    } finally {
      refreshing.current = false;
      setLoading(false);
    }
  }, []);
  useEffect(()=>{if(!prefs?.UpdaterConfigured)return;let active=true;const check=async()=>{if(busyRef.current)return;try{const v=await api.checkLauncher();if(active)setAvailableUpdate(v)}catch{}};const first=setTimeout(check,3000);const timer=setInterval(check,300000);return()=>{active=false;clearTimeout(first);clearInterval(timer)}},[prefs?.UpdaterConfigured]);
  const syncPrefs = useCallback(async () => {
    try {
      setPrefs(await api.preferences());
    } catch (e) {
      setError(errorText(e));
    }
  }, []);
  useEffect(() => {
    void syncPrefs();
    void api.defaultCover().then(v=>setDefaultCover(v||design+"imgContent.png")).catch(()=>{});
    if (!javaStartup.current) {
      javaStartup.current = true;
      setJavaBusy(true);
      void (async () => {
        await refresh();
        try { setJava(await api.java(true)); }
        catch { setJavaError(true); }
        finally { setJavaBusy(false); }
      })();
    }
    let alive = true;
    let inFlight = false;
    const poll = async () => {
      if (inFlight) return;
      inFlight = true;
      try {
        const s = await api.state();
        if (alive) setState(s);
      } catch {
        /* initial backend startup */
      } finally {
        inFlight = false;
      }
    };
    void poll();
    const timer = setInterval(poll, 330);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [syncPrefs, refresh]);
  useEffect(() => {
    const timer = setInterval(() => {
      if (!busyRef.current) void refresh();
    }, 5000);
    return () => clearInterval(timer);
  }, [refresh]);
  useEffect(() => {
    busyRef.current = busy || settingsOpen;
  }, [busy, running, settingsOpen]);
  useEffect(() => {
    setOptions(false);
    setPanorama(undefined);
    if (!meta?.id || !pack?.InstalledVersion || running) return;
    const id = meta.id;
    let active = true;
    setPanoramaOn(localStorage.getItem("panorama:" + id) === "1");
    api
      .panorama(id)
      .then((p) => {
        if (active) setPanorama(p?.Faces?.length === 6 ? p : undefined);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [meta?.id, pack?.InstalledVersion, running]);
  useEffect(() => {
    if (notice) {
      const t = setTimeout(() => setNotice(""), 5000);
      return () => clearTimeout(t);
    }
  }, [notice]);
  useEffect(() => {
    if (!running && state?.Core.Game.Error) {
      setError(state.Core.Game.Error);
    }
  }, [running, state?.Core.Game.Error]);
  useEffect(() => {
    function key(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setConfirm(undefined);
        setVerification(undefined);
        setProfileOpen(false);
        setSettingsOpen(false);
        setOptions(false);
      }
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, []);

  async function perform(action: Action, id = selected) {
    if (busyRef.current || !id || running) return;
    if (action === "play" && !prefs?.Settings.username) {
      setLaunchWanted(true);
      setNickname("");
      setProfileOpen(true);
      return;
    }
    busyRef.current = true;
    setWorking(action);
    setError("");
    setOptions(false);
    try {
      const result = await api.action(action, id);
      if (["install", "update", "reinstall", "repair_game", "play"].includes(action)) {
        try {
          const status = await api.java();
          setJava(old => ({ ...status, Latest: old?.Latest || "", Checked: old?.Checked || false, CheckProblem: old?.CheckProblem || "", UpdateAvailable: Boolean(old?.UpdateAvailable && old.Version === status.Version) }));
        } catch { /* The game/pack operation already succeeded. */ }
      }
      if (result.Verification) {
        setVerification({ id, data: result.Verification });
      } else if (result.Message) {
        setNotice(result.Message);
      } else if (action !== "play") {
        setNotice("Операция завершена");
      }
    } catch (e) {
      if(errorText(e).includes("context canceled"))setNotice("Операция отменена");
      else setError(errorText(e));
    } finally {
      try {
        setState(await api.state());
      } catch {}
      await refresh();
      busyRef.current = false;
      setWorking("");
    }
  }
  async function save(s: Settings) {
    await api.save(s);
    await syncPrefs();
  }
  async function saveName() {
    if (!prefs) return;
    try {
      await save({ ...prefs.Settings, username: nickname.trim() });
      setProfileOpen(false);
      setLaunchWanted(false);
      if (launchWanted) {
        setNotice("Никнейм сохранён. Нажмите «Играть».");
      }
    } catch (e) {
      setError(errorText(e));
    }
  }
  function chooseAction(action: Action) {
    if (!meta) return;
    const id = meta.id;
    if (action === "delete")
      setConfirm({
        title: "Удалить сборку?",
        description:
          "Будут удалены все файлы сборки, включая миры и локальные настройки. Java останется установленной.",
        label: "Удалить",
        danger: true,
        run: () => void perform(action, id),
      });
    else if (action === "reinstall")
      setConfirm({
        title: "Переустановить сборку?",
        description:
          "Моды, конфиги и игра будут скачаны заново. Миры и скриншоты сохранятся. Старая сборка будет помещена в резервную копию.",
        label: "Переустановить",
        run: () => void perform(action, id),
      });
    else void perform(action, id);
  }
  const action: Action =
    pack?.Status === "update_available"
      ? "update"
      : pack?.Status === "not_installed"
        ? "install"
        : pack?.Status === "repair_required"
          ? "reinstall"
          : "play";
  const launching = working === "play" || state?.Busy === "play";
  const actionLabel = running
    ? "ОСТАНОВИТЬ"
    : launching
      ? "ИГРАТЬ"
      : busy
        ? "ОТМЕНИТЬ"
        : pack?.Status==="unpublished" ? "НЕДОСТУПНА" : actionLabels[action];
  const progress = state?.Progress;
  const stepProgress = progress?.Stage === "java" || progress?.Stage === "game";
  const pTotal =
    working === "updating_launcher"
      ? state?.Progress.StepTotal || 0
      : stepProgress
        ? progress?.StepTotal || 0
        : progress?.TotalBytes || progress?.Total || 0;
  const pCurrent =
    working === "updating_launcher"
      ? state?.Progress.StepCurrent || 0
      : stepProgress
        ? progress?.StepCurrent || 0
        : progress?.TotalBytes
          ? progress.DownloadedBytes
          : progress?.Processed || 0;
  const percent =
    pTotal > 0 ? Math.min(100, Math.max(0, (pCurrent / pTotal) * 100)) : 0;
  const installed =
    !!pack && pack.Status !== "not_installed";
  const published = pack?.Status !== "unpublished";
  const playable =
    !!pack && published && pack.Compatible && catalog.Online && !running && !loading;
  const groups=[
    {label:"Установленные", items:catalog.Items.filter(item=>item.Status!=="not_installed")},
    {label:"Доступные", items:catalog.Items.filter(item=>item.Status==="not_installed")}
  ];
  return (
    <main className="shell">
      <header className="topbar">
        <button
          className="brand"
          title="Обновить список сборок"
          disabled={blocked}
          onClick={() => void refresh(true)}
        >
          <Logo />
          <span>ECLYPS</span>
        </button>
        <div className="drag-area" onDoubleClick={() => void api.fit()} />
        <button
          className="profile"
          title="Изменить никнейм"
          onClick={() => {
            setNickname(prefs?.Settings.username || "");
            setProfileOpen((v) => !v);
            setSettingsOpen(false);
            setLaunchWanted(false);
          }}
          disabled={!prefs || busy}
        >
          <LineIcon name="user" size={30} />
          <span>{prefs?.Settings.username || "Введите имя"}</span>
          <Img name="imgChevronDown1" />
        </button>
        <div className="gear-slot">
          <button
            className={settingsOpen ? "active" : ""}
            aria-label="Настройки"
            title="Настройки"
            onClick={() => {
              setSettingsOpen((v) => !v);
              setProfileOpen(false);
            }}
          >
            <Gear />
          </button>
        </div>
        <div className="window-controls">
          <button
            title="Свернуть"
            aria-label="Свернуть"
            onClick={() => void Window.Minimise()}
          >
            <Img name="imgVector6" />
          </button>
          <button
            title="Развернуть"
            aria-label="Развернуть"
            onClick={() => void api.fit()}
          >
            <Img name="imgMaximize" />
          </button>
          <button
            className="close-window"
            title="Закрыть"
            aria-label="Закрыть"
            onClick={() => {
              if (busy || running)
                setConfirm({
                  title: "Закрыть лаунчер?",
                  description:
                    "Дождитесь завершения операции или закройте Minecraft перед выходом.",
                  label: "Вернуться",
                  run: () => {},
                });
              else void Window.Close();
            }}
          >
            <CloseIcon />
          </button>
        </div>
      </header>
      <section className="body">
        <aside className="sidebar" aria-label="Сборки">
          {loading ? (
            <div className="side-status">Подключение…</div>
          ) : catalog.Items.length === 0 ? (
            <div className="side-status">
              {catalog.Online ? "Здесь пока пусто" : "Репозиторий недоступен"}
              {!catalog.Online && <button className="secondary" onClick={() => void refresh()}>Повторить</button>}
            </div>
          ) : (
            groups.map(group=><section className="pack-category" key={group.label}>
              <h3>{group.label}<span>{group.items.length}</span></h3>
              {group.items.length===0&&<div className="category-empty">Нет сборок</div>}
              {group.items.map((item) => {
              const m = item.Remote.metadata;
              return (
                <div className="pack-wrapper" key={m.id}>
                  <button
                    className={`pack-item ${selected === m.id ? "selected" : ""}`}
                    disabled={blocked}
                    onClick={() => setSelected(m.id)}
                  >
                    <span className="stripe" />
                    <Art
                      entry={m.icon}
                      fallback={
                        m.id.startsWith("ve-rune")
                          ? design + "imgRectangle1.png"
                          : undefined
                      }
                      className="pack-icon"
                      alt=""
                    />
                    <span className="pack-details">
                      <strong title={m.name}>{m.name}</strong>
                      <small>
                        v{m.version} ·{" "}
                        {m.platform?.startsWith("darwin")
                          ? "MAC"
                          : m.platform?.startsWith("windows")
                            ? "WIN"
                            : m.platform?.startsWith("linux")
                              ? "LINUX"
                              : "—"}
                      </small>
                    </span>
                    {item.Status==="unpublished" && <span className="update-dot unavailable" title="Удалена из репозитория"/>}
                    {item.Status === "update_available" && (
                      <span
                        className="update-dot"
                        title="Доступно обновление"
                      />
                    )}
                  </button>
                </div>
              );
            })}
            </section>)
          )}
        </aside>
        <section className="content" aria-label="Выбранная сборка">
          {meta ? (
            <>
              <Art
                entry={meta.cover}
                fallback={defaultCover}
                className="cover"
              />
              {panorama && panoramaOn && <Panorama capture={panorama} />}
              <div className="cover-shade" />
              {(!published || !pack.Compatible || (!catalog.Online && !loading)) && (
                <div className="platform-warning">
                  {!catalog.Online ? "Нет подключения к Repository" : !published ? "Сборка удалена из репозитория. Локальные файлы сохранены." : pack.Problem || "Сборка недоступна на этой платформе"}
                </div>
              )}
              <div className="actions">
                <button
                  className={`primary-action ${running ? "stop" : launching ? "play" : busy ? "cancel" : action}`}
                  disabled={
                    !running &&
                    ((!busy && !playable) ||
                      (busy && !state?.Busy) ||
                      launching)
                  }
                  onClick={() => {
                    if (running)
                      void api.stop().catch((e) => setError(errorText(e)));
                    else if (busy) void api.cancel();
                    else chooseAction(action);
                  }}
                >
                  <LineIcon
                    name={
                      running
                        ? "stop"
                        : busy && !launching
                          ? "close"
                          : action === "play"
                            ? "play"
                            : action === "install"
                              ? "download"
                              : "reload"
                    }
                    size={26}
                  />
                  <span>{actionLabel}</span>
                </button>
                <button
                  className="square-action"
                  title="Открыть папку сборки"
                  aria-label="Открыть папку сборки"
                  disabled={!installed || busy}
                  onClick={() =>
                    api.folder(meta.id).catch((e) => setError(errorText(e)))
                  }
                >
                  <Img name="imgFolder" />
                </button>
                <div className={`more-group ${options ? "expanded" : ""}`}>
                  <button
                    className={`square-action more ${options ? "expanded" : ""}`}
                    title="Дополнительные действия"
                    aria-label="Дополнительные действия"
                    aria-expanded={options}
                    disabled={!installed || blocked}
                    onClick={() => setOptions((v) => !v)}
                  >
                    <Img name="imgEllipsis1" />
                    <CloseIcon />
                  </button>
                  <div
                    className={`action-menu ${options ? "open" : ""}`}
                    aria-hidden={!options}
                  >
                    <button
                      disabled={blocked || !options}
                      onClick={() => chooseAction("verify")}
                    >
                      <LineIcon name="check" />
                      Проверить файлы
                    </button>
                    <button
                      disabled={blocked || !options || !catalog.Online || !published}
                      onClick={() => chooseAction("repair_game")}
                    >
                      <LineIcon name="reload" />
                      Восстановить игру
                    </button>
                    <button
                      disabled={blocked || !options || !catalog.Online || !published}
                      onClick={() => chooseAction("reinstall")}
                    >
                      <LineIcon name="download" />
                      Переустановить
                    </button>
                    <button
                      className="danger-text"
                      disabled={blocked || !options}
                      onClick={() => chooseAction("delete")}
                    >
                      <LineIcon name="trash" />
                      Удалить
                    </button>
                  </div>
                </div>
                {panorama && (
                  <button
                    className="square-action panorama-toggle"
                    title={panoramaOn ? "Обложка" : "Панорама"}
                    aria-label="Переключить обложку"
                    onClick={() =>
                      setPanoramaOn((v) => {
                        localStorage.setItem(
                          "panorama:" + meta.id,
                          v ? "0" : "1",
                        );
                        return !v;
                      })
                    }
                  >
                    <LineIcon
                      name={panoramaOn ? "image" : "panorama"}
                      size={26}
                    />
                  </button>
                )}
              </div>
            </>
          ) : (
            <><img className="cover" src={defaultCover} draggable={false} alt="" />{!catalog.Online && !loading && <div className="platform-warning">Нет соединения с Repository</div>}</>
          )}
        </section>
      </section>
      <footer className="footer">
        <div className="status">
          <span
            className={`status-dot ${catalog.Online ? (busy ? "yellow" : "green") : "offline"}`}
          >
            {catalog.Online && !busy && <Img name="imgCircle2" />}
          </span>
          <span>
            {busy
              ? stageNames[progress?.Stage || working] || "Выполняется"
              : running
                ? "Игра запущена"
                : catalog.Online
                  ? !pack ? "Нет сборок" : pack.Status === "unpublished" ? "Удалена из репозитория" : pack.Status === "repair_required" ? "Требуется восстановление" : pack.Status === "update_available"
                    ? "Есть обновление"
                    : pack?.Status === "not_installed"
                      ? "Не установлена"
                      : "Готово к запуску"
                  : loading
                    ? "Подключение"
                    : "Нет подключения"}
          </span>
        </div>
        <div className="progress-area">
          {busy &&
            (pTotal > 0 ? (
              <>
                <div className="progress-bar">
                  <i style={{ width: percent + "%" }} />
                </div>
                <span>
                  {Math.floor(percent)}% {progress?.Detail || ""}
                </span>
              </>
            ) : (
              <div className="progress-bar indeterminate">
                <i />
              </div>
            ))}
        </div>
        <div className="memory">
          <Img name="imgMemoryStick1" />
          <span>
            {prefs ? `${prefs.Settings.ram_gib}/${prefs.TotalRAM} GB` : "— GB"}
          </span>
        </div>
        <div className="version">{availableUpdate?<button className="text-button" onClick={()=>setSettingsOpen(true)} title="Доступно обновление">↑ ECLYPS {availableUpdate}</button>:<>ECLYPS {prefs?.Version || "…"}</>}</div>
      </footer>
      {profileOpen && (
        <div className="profile-panel popover">
          <h2>Профиль</h2>
          <label>
            Никнейм
            <input
              autoFocus
              maxLength={16}
              value={nickname}
              onChange={(e) => setNickname(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") void saveName();
              }}
              placeholder="Имя игрока"
            />
          </label>

          <button className="secondary accent" onClick={() => void saveName()}>
            Сохранить
          </button>
        </div>
      )}
      {settingsOpen && prefs && (
        <SettingsPanel
          defaultCover={defaultCover}
          setDefaultCover={setDefaultCover}
          prefs={prefs}
          availableUpdate={availableUpdate}
          setAvailableUpdate={setAvailableUpdate}
          updateReady={updateReady}
          setUpdateReady={setUpdateReady}
          java={java}
          setJava={setJava}
          javaBusy={javaBusy}
          setJavaBusy={setJavaBusy}
          javaError={javaError}
          setJavaError={setJavaError}
          busy={blocked}
          save={async (s) => {
            await save(s);
            setSettingsOpen(false);
            await refresh();
          }}
          close={() => setSettingsOpen(false)}
          report={setError}
          run={async (name, fn) => {
            if (busyRef.current && !settingsOpen) return;
            setWorking(name);
            try {
              await fn();
            } catch (e) {
              setError(errorText(e));
            } finally {
              setWorking("");
              try {
                setState(await api.state());
              } catch {}
            }
          }}
          confirm={setConfirm}
        />
      )}
      {verification && (
        <div className="modal-backdrop">
          <div className="modal">
            <h2>Проверка файлов</h2>
            <p>
              Проверено: {verification.data.Total} · исправно:{" "}
              {verification.data.Valid}
            </p>
            <p>
              Отсутствует: {verification.data.Missing?.length || 0} · изменено:{" "}
              {verification.data.Modified?.length || 0}
            </p>
            {[
              ...(verification.data.Missing || []),
              ...(verification.data.Modified || []),
            ].length > 0 && (
              <div className="file-list">
                {[
                  ...(verification.data.Missing || []),
                  ...(verification.data.Modified || []),
                ].map((f) => (
                  <div key={f.path}>{f.path}</div>
                ))}
              </div>
            )}
            <p className="muted">
              Восстановление затронет только управляемые папки сборки.
            </p>
            <div className="modal-actions">
              <button
                className="secondary"
                onClick={() => setVerification(undefined)}
              >
                Закрыть
              </button>
              <button
                className="secondary accent"
                disabled={
                  !catalog.Online ||
                  catalog.Items.find(p=>p.Remote.metadata.id===verification.id)?.Status==="unpublished" ||
                  blocked ||
                  verification.data.Valid === verification.data.Total
                }
                onClick={() => {
                  const id = verification.id;
                  setVerification(undefined);
                  void perform("repair", id);
                }}
              >
                Восстановить
              </button>
            </div>
          </div>
        </div>
      )}
      {confirm && (
        <div className="modal-backdrop">
          <div className="modal">
            <h2>{confirm.title}</h2>
            <p>{confirm.description}</p>
            <div className="modal-actions">
              <button
                className="secondary"
                onClick={() => setConfirm(undefined)}
              >
                Отмена
              </button>
              <button
                className={`secondary ${confirm.danger ? "danger" : "accent"}`}
                onClick={() => {
                  const run = confirm.run;
                  setConfirm(undefined);
                  run();
                }}
              >
                {confirm.label}
              </button>
            </div>
          </div>
        </div>
      )}
      {notice && (
        <div className="toast" role="status">
          {notice}
          <button onClick={() => setNotice("")} aria-label="Закрыть">
            ×
          </button>
        </div>
      )}
      {error && (
        <div className="toast error" role="alert">
          <div>
            Операция не выполнена<small>{error}</small>
          </div>
          <button onClick={() => setError("")} aria-label="Закрыть">
            ×
          </button>
        </div>
      )}
    </main>
  );
}

type PanelProps = {
 defaultCover: string;
 setDefaultCover: (v:string)=>void;
  prefs: Preferences;
  availableUpdate:string;
  setAvailableUpdate:(s:string)=>void;
  updateReady:boolean;
  setUpdateReady:(v:boolean)=>void;
  java: JavaStatus | undefined;
  setJava: (value: JavaStatus) => void;
  javaBusy: boolean;
  setJavaBusy: (value: boolean) => void;
  javaError: boolean;
  setJavaError: (value: boolean) => void;
  busy: boolean;
  save: (s: Settings) => Promise<void>;
  close: () => void;
  report: (s: string) => void;
  run: (name: string, fn: () => Promise<void>) => Promise<void>;
  confirm: (c: Confirm) => void;
};
function SettingsPanel({
  defaultCover,setDefaultCover,
  prefs, availableUpdate,setAvailableUpdate,updateReady,setUpdateReady,java, setJava, javaBusy, setJavaBusy, javaError, setJavaError,
  busy,
  save,
  close,
  report,
  run,
  confirm,
}: PanelProps) {
  const [draft, setDraft] = useState({
    ...prefs.Settings,
    repository_url: prefs.Settings.repository_url || prefs.DefaultRepositoryURL,
    local_repository_url: prefs.Settings.local_repository_url || prefs.DefaultLocalRepositoryURL,
  });
  const [args, setArgs] = useState((prefs.Settings.jvm_args || []).join("\n"));
  const [checked,setChecked]=useState(false);
  const update={status:updateReady?"ready":availableUpdate?"available":checked?"current":"idle",version:availableUpdate};
  const [saving, setSaving] = useState(false);
  const patch = (p: Partial<Settings>) => setDraft((v) => ({ ...v, ...p }));
  async function javaCheck() {
    setJavaBusy(true);
    try {
      setJava(await api.java(true));
      setJavaError(false);
    } catch (e) {
      report(errorText(e));
    } finally {
      setJavaBusy(false);
    }
  }
  function javaAction(action: "install" | "delete") {
    void run(action + "_java", async () => {
      setJavaBusy(true);
      try {
        setJava(await api.javaAction(action));
      } finally {
        setJavaBusy(false);
      }
    });
  }
  async function launcherUpdate() {
    if (update.status === "ready") {
      await run("restarting_launcher", async()=>{try{await api.restartLauncher();}catch(e){setUpdateReady(false);setAvailableUpdate("");setChecked(false);throw e;}});
      return;
    }
    if (update.status === "available") {
      await run("updating_launcher", async () => {
        await api.updateLauncher();
        setUpdateReady(true);
      });
      return;
    }
    await run("checking_launcher", async () => {
      const version = await api.checkLauncher();
      setAvailableUpdate(version);setChecked(true);
    });
  }
  const javaText = !java
    ? javaError
      ? "Не удалось проверить"
      : "Проверка…"
    : java.Problem
      ? "Повреждена"
      : !java.Installed
        ? java.Checked && java.Latest
          ? "Доступна установка"
          : "Не установлена"
        : java.CheckProblem
          ? "Установлена · проверка обновлений недоступна"
          : java.Checked
          ? java.UpdateAvailable
            ? "Доступно обновление"
            : "Актуальна"
          : "Установлена";
  return (
    <div className="settings-panel popover">
      <div className="panel-heading">
        <h2>Настройки</h2>
        <button
          className="icon-close"
          aria-label="Закрыть настройки"
          onClick={close}
        >
          ×
        </button>
      </div>
      <div className="settings-scroll">
        <div className="settings-column">
        <section className="default-cover-setting"><h3>Фон по умолчанию</h3><div className="cover-settings-row"><img src={defaultCover} alt="Фон"/><label className="secondary">Выбрать PNG<input type="file" accept="image/png" disabled={busy} onChange={async e=>{const f=e.target.files?.[0];if(!f)return;try{if(f.size>12*1024*1024)throw Error("Файл слишком большой");const data=await new Promise<string>((resolve,reject)=>{const r=new FileReader();r.onload=()=>resolve(String(r.result));r.onerror=reject;r.readAsDataURL(f)});await api.setDefaultCover(data);setDefaultCover(data)}catch(e){report(errorText(e))}}}/></label><button className="secondary" disabled={busy} onClick={()=>void api.setDefaultCover("").then(()=>setDefaultCover(design+"imgContent.png")).catch(e=>report(errorText(e)))}>Сбросить</button></div></section>
        <section>
          <h3>Java</h3>
          <div className="java-row">
            <div>
              <strong>Eclipse Temurin 21</strong>
              <small>
                {java?.Version || "Java Runtime Environment"}
                {java?.Architecture ? ` · ${java.Architecture}` : ""}
              </small>
            </div>
            <span
              className={
                java?.Checked && !java.UpdateAvailable ? "green-text" : "muted"
              }
            >
              {javaText}
            </span>
          </div>
          {java?.CheckProblem && !java.Installed && <small>Java будет установлена из репозитория при установке сборки.</small>}
          {java?.Latest && java.UpdateAvailable && (
            <small>Новая версия: {java.Latest}</small>
          )}
          <div className="java-actions">
            <button
              className="secondary danger-text"
              disabled={busy || javaBusy || !java?.Present}
              onClick={() =>
                confirm({
                  title: "Удалить Java 21?",
                  description:
                    "Сборки не будут удалены. Java будет установлена снова при необходимости.",
                  label: "Удалить",
                  danger: true,
                  run: () => javaAction("delete"),
                })
              }
            >
              Удалить
            </button>
            <button
              className="secondary"
              disabled={busy || javaBusy}
              onClick={() => void javaCheck()}
            >
              Проверить обновление
            </button>
            <button
              className="secondary"
              disabled={
                busy ||
                javaBusy ||
                !java ||
                (!java.Installed && !java.Latest) ||
                (java.Installed && !java.UpdateAvailable)
              }
              onClick={() => javaAction("install")}
            >
              {java?.Installed ? "Обновить" : "Установить"}
            </button>
          </div>
        </section>
        <section>
          <h3>Репозиторий</h3>
          <div className="repository-field">
            <div className="label-row">
              <label htmlFor="repository-url">Основной адрес</label>
              <button className="text-button" onClick={()=>patch({repository_url:prefs.DefaultRepositoryURL})} aria-label="Сбросить основной адрес">Сбросить</button>
            </div>
            <input id="repository-url" type="url" placeholder={prefs.DefaultRepositoryURL||"По умолчанию"} value={draft.repository_url} onChange={e=>patch({repository_url:e.target.value})}/>
          </div>
          <div className="repository-field">
            <div className="label-row">
              <label htmlFor="local-repository-url">Локальный адрес</label>
              <button className="text-button" onClick={()=>patch({local_repository_url:prefs.DefaultLocalRepositoryURL})} aria-label="Сбросить локальный адрес">Сбросить</button>
            </div>
            <input id="local-repository-url" type="url" placeholder={prefs.DefaultLocalRepositoryURL||"По умолчанию"} value={draft.local_repository_url} onChange={e=>patch({local_repository_url:e.target.value})}/>
          </div>
        </section>
        </div>
        <div className="settings-column">
        <section>
          <h3>Оперативная память</h3>
          <div className="label-row">
            <span>Выделенная память</span>
            <label className="ram-input">
              <input
                type="number"
                min={1}
                max={Math.max(1, prefs.TotalRAM - 2)}
                value={draft.ram_gib}
                onChange={(e) => patch({ ram_gib: Number(e.target.value) })}
              />{" "}
              ГБ
            </label>
          </div>
          <input
            className="range"
            style={{
              background: `linear-gradient(to right, var(--accent) ${Math.max(0, Math.min(100, ((draft.ram_gib - 1) / Math.max(1, prefs.TotalRAM - 3)) * 100))}%, #303141 0)`,
            }}
            type="range"
            min={1}
            max={Math.max(1, prefs.TotalRAM - 2)}
            value={draft.ram_gib}
            onChange={(e) => patch({ ram_gib: Number(e.target.value) })}
          />
          <div className="label-row muted">
            <span>Всего: {prefs.TotalRAM} ГБ</span>
            <button
              className="text-button"
              onClick={() => patch({ ram_gib: prefs.RecommendedRAM })}
            >
              Сбросить
            </button>
          </div>
        </section>
        <section>
          <h3>Параметры запуска</h3>
          <label>Сборщик мусора</label>
          <div className="gc-options">
            <button
              className={draft.gc === "g1" ? "chosen" : ""}
              onClick={() => patch({ gc: "g1" })}
            >
              G1GC <small>По умолчанию</small>
            </button>
            <button
              className={draft.gc === "zgc" ? "chosen" : ""}
              onClick={() => patch({ gc: "zgc" })}
            >
              Generational ZGC
            </button>
          </div>
          <div className="label-row">
            <label>Дополнительные аргументы JVM</label>
            <button className="text-button" onClick={() => setArgs("")}>
              Сбросить
            </button>
          </div>
          <textarea
            rows={2}
            placeholder="Один аргумент в строке"
            value={args}
            onChange={(e) => setArgs(e.target.value)}
          />
        </section>
        </div>
      </div>
      <div className="panel-footer">
        <div className="launcher-update">
          <div className="launcher-version">
            <h3>ECLYPS PACK</h3>
            <small>Версия {prefs.Version}</small>
            {update.status==="current"&&<small className="green-text">Актуальная версия</small>}
            {update.status==="available"&&<small className="green-text">Доступна {update.version}</small>}
            {update.status==="ready"&&<small className="green-text">Установщик готов</small>}
            {!prefs.UpdaterConfigured&&<small>Канал не настроен</small>}
          </div>
          <button className="secondary" disabled={busy||!prefs.UpdaterConfigured} onClick={()=>void launcherUpdate()}>
            {update.status==="ready"?"Установить обновление":update.status==="available"?"Обновить лаунчер":"Проверить обновление"}
          </button>
        </div>
        <button className="secondary" onClick={close}>
          Отмена
        </button>
        <button
          className="secondary accent"
          disabled={busy || saving}
          onClick={async () => {
            setSaving(true);
            try {
              await save({
                ...draft,
                jvm_args: args
                  .split("\n")
                  .map((x) => x.trim())
                  .filter(Boolean),
                repository_url: draft.repository_url.trim() === prefs.DefaultRepositoryURL ? "" : draft.repository_url.trim(),
                local_repository_url: draft.local_repository_url.trim() === prefs.DefaultLocalRepositoryURL ? "" : draft.local_repository_url.trim(),
              });
            } catch (e) {
              report(errorText(e));
            } finally {
              setSaving(false);
            }
          }}
        >
          Сохранить
        </button>
      </div>
    </div>
  );
}

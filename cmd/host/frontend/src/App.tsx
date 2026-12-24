import { useEffect, useRef, useState } from "react";
import { Call, Window } from "@wailsio/runtime";
import "./host.css";

type Meta = {
  id: string;
  name: string;
  version: string;
  minecraft_version: string;
  loader_version: string;
  platform: string;
  update_dirs: string[];
};
type RemotePack = { metadata: Meta; file_count: number; pack_size: number; prepared: boolean };
type Local = {
  Metadata: Meta;
  Icon: string;
  Cover: string;
  Folders: string[];
  Prepared: boolean;
  Testing: boolean;
};
type Draft = {
  Name: string;
  Version: string;
  Minecraft: string;
  Loader: string;
  UpdateDirs: string[];
  Icon: string;
  Cover: string;
};
type Config = {
  RepositoryURL: string;
  AdminKey: string;
  Username: string;
  RAMGiB: number;
  GC: string;
  JVMArgs: string[];
};
type Preview = {
  Changed: boolean;
  Conflict: boolean;
  Published: string;
  Added: number;
  Modified: number;
  Removed: number;
};
type State = {
  Busy: string;
  Detail: string;
  Current: number;
  Total: number;
  Game: { Running: boolean; PackID: string; Error: string };
};
const call = <T,>(method: string, ...args: unknown[]) =>
  Call.ByName("main.HostService." + method, ...args) as Promise<T>;
const initial = (): Draft => ({
  Name: "",
  Version: "1.0.0",
  Minecraft: "1.21.1",
  Loader: "",
  UpdateDirs: ["mods", "kubejs"],
  Icon: "",
  Cover: "",
});
const paths: Record<string, string> = {
  plus: "M12 5v14M5 12h14",
  reload: "M20 11a8 8 0 1 0-2 6M20 4v7h-7",
  folder: "M3 7V5h7l2 3h9v12H3z",
  more: "M5 12h.01M12 12h.01M19 12h.01",
  close: "M6 6l12 12M18 6 6 18",
  gear: "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM9 3l1-1h4l1 3 2 1 3-1 2 4-2 2v2l2 2-2 4-3-1-2 1-1 3h-4l-1-3-2-1-3 1-2-4 2-2v-2L2 9l2-4 3 1 2-1z",
  save: "M4 3h13l3 3v15H4zM8 3v7h8V3M8 21v-7h8v7",
  download: "M12 3v12m-5-5 5 5 5-5M4 17v4h16v-4",
  upload: "M12 16V4M7 9l5-5 5 5M4 16v4h16v-4",
  play: "M8 4l13 8-13 8z",
  stop: "M6 6h12v12H6z",
  trash: "M4 7h16M9 7V4h6v3M7 7l1 14h8l1-14M10 10v7m4-7v7",
  check: "m5 12 4 4 10-10",
  image: "M4 4h16v16H4zM4 16l5-5 4 4 3-3 4 4M15 8h.01",
  minus: "M5 12h14",
  max: "M5 5h14v14H5z",
  sync: "M20 7h-5m5 0V2m0 5a8 8 0 0 0-14-2M4 17h5m-5 0v5m0-5a8 8 0 0 0 14 2",
};
function Icon({ name, size = 20 }: { name: string; size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={name === "more" ? 3 : 1.75}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={paths[name]} />
    </svg>
  );
}
function Btn({
  icon,
  children,
  onClick,
  disabled = false,
  cls = "",
  title,
}: {
  icon: string;
  children?: React.ReactNode;
  onClick: () => void;
  disabled?: boolean;
  cls?: string;
  title?: string;
}) {
  return (
    <button
      title={title}
      aria-label={title}
      className={"btn " + cls}
      onClick={onClick}
      disabled={disabled}
    >
      <Icon name={icon} />
      {children}
    </button>
  );
}
function defaultArt() {
  return (
    <span className="default-art">
      <Icon name="image" size={32} />
    </span>
  );
}
export default function App() {
  const [version,setVersion]=useState("…");
  const [list, setList] = useState<Meta[]>([]);
  const [remoteList, setRemoteList] = useState<RemotePack[]>([]);
  const [repositoryState,setRepositoryState]=useState<"checking"|"online"|"offline">("checking");
  const remoteRefresh=useRef(false);
  const [remoteSelected,setRemoteSelected]=useState(false);
  const [local, setLocal] = useState<Local>();
  const [draft, setDraft] = useState<Draft>(initial);
  const [selected, setSelected] = useState("");
  const [platform, setPlatform] = useState("");
  const [loaders, setLoaders] = useState<string[]>([]);
  const [config, setConfig] = useState<Config>();
  const [state, setState] = useState<State>();
  const [working, setWorking] = useState("");
  const [preview, setPreview] = useState<Preview>();
  const [dirty, setDirty] = useState(false);
  const [settings, setSettings] = useState(false);
  const [menu, setMenu] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [confirm, setConfirm] = useState<{
    title: string;
    description: string;
    run: () => void;
  }>();
  const lock = useRef(false);
  const busy = !!(working || state?.Busy);
  const running = !!state?.Game.Running;
  const disabled = busy || running;
  async function refreshRemote() {
    if(remoteRefresh.current)return;
    remoteRefresh.current=true;
    try{
      const values=await call<RemotePack[]>("GetRemoteList")||[];
      setRemoteList(values);setRepositoryState("online");
      return values;
    }catch{setRepositoryState("offline");}
    finally{remoteRefresh.current=false;}
  }
  async function refreshList() {
    setList((await call<Meta[]>("GetList")) || []);
    await refreshRemote();
  }
  function selectRemote(id:string) {
    setSelected(id);setRemoteSelected(true);setLocal(undefined);
    setDraft(initial());setDirty(false);setPreview(undefined);setMenu(false);setSettings(false);
  }
  function navigate(fn:()=>void){
    if(dirty){setConfirm({title:"Отменить несохранённые изменения?",description:"Текущие изменения не будут сохранены.",run:fn});}
    else fn();
  }
  async function select(id: string) {
    const p = await call<Local>("GetPack", id);
    setLocal(p);
    setRemoteSelected(false);
    setSelected(id);
    setDraft({
      Name: p.Metadata.name,
      Version: p.Metadata.version,
      Minecraft: p.Metadata.minecraft_version,
      Loader: p.Metadata.loader_version,
      UpdateDirs: p.Metadata.update_dirs || [],
      Icon: "",
      Cover: "",
    });
    setDirty(false);
    setPreview(p.Prepared ? await call<Preview>("Reload", id) : undefined);
    setMenu(false);
  }
  function create() {
    void call<string[]>("LoaderVersions")
      .then((v) => {
        if (v?.length) { setLoaders(v); setDraft(d => d.Loader ? d : {...d, Loader: v[0]}); }
      })
      .catch(e => setError(String(e)));
    setLocal(undefined);
    setRemoteSelected(false);
    setSelected("");
    setDraft(initial());
    setPreview(undefined);
    setDirty(false);
    setMenu(false);
  }
  useEffect(() => {
    void (async () => {
      try {
        setPlatform(await call<string>("Platform"));
        setVersion(await call<string>("Version"));
        setConfig(await call<Config>("GetConfig"));
        const values = await call<Meta[]>("GetList");
        setList(values || []);
        const published=await refreshRemote();
        if (values?.length) await select(values[0].id);
        else if(published?.length) selectRemote(published[0].metadata.id);
        else create();
      } catch (e) {
        setError(String(e));
      }
    })();
    let active = true;
    let polling = false;
    const timer = setInterval(async () => {
      if (polling) return;
      polling = true;
      try {
        const s = await call<State>("GetState");
        if (active) setState(s);
      } catch {
      } finally {
        polling = false;
      }
    }, 250);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, []);
  useEffect(()=>{
    if(busy||settings)return;
    const timer=setInterval(()=>{if(!lock.current)void refreshRemote();},10000);
    return()=>clearInterval(timer);
  },[busy,settings]);
  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => setMessage(""), 4000);
    return () => clearTimeout(t);
  }, [message]);
  async function run(label: string, fn: () => Promise<void>) {
    if (lock.current) return;
    lock.current = true;
    setWorking(label);
    setError("");
    setMenu(false);
    try {
      await fn();
    } catch (e) {
      if(String(e).includes("context canceled"))setMessage("Операция отменена");
      else setError(String(e));
      try {
        await refreshList();
      } catch {}
    } finally {
      try {
        setState(await call<State>("GetState"));
      } catch {}
      setWorking("");
      lock.current = false;
    }
  }
  function edit(p: Partial<Draft>) {
    setDraft((d) => ({ ...d, ...p }));
    setDirty(true);
    setPreview(undefined);
  }
  async function save() {
    await run("Сохранение", async () => {
      if (!selected) return;
      await call<Local>("Save", selected, draft);
      await refreshList();
      await select(selected);
      setMessage("Сохранено");
    });
  }
  function chooseFile(field: "Icon" | "Cover", file?: File) {
    if (!file) return;
    if (file.size > 12 * 1024 * 1024) {
      setError("Изображение слишком большое");
      return;
    }
    const reader = new FileReader();
    reader.onload = () => edit({ [field]: String(reader.result) });
    reader.readAsDataURL(file);
  }
  function action(name: string, label: string, refresh = true) {
    void run(label, async () => {
      await call(name, selected);
      if (refresh) {
        await refreshList();
        await select(selected);
      }
      setMessage(label + " завершено");
    });
  }
  function deletePack(test: boolean) {
    setMenu(false);
    setConfirm({
      title: test ? "Удалить тестовый запуск?" : "Удалить локальную сборку?",
      description: test
        ? "Будут удалены тестовые миры и настройки. Исходная сборка не изменится."
        : "Исходная сборка и тестовый инстанс будут удалены с этого компьютера. Публикация в Repository останется.",
      run: () =>
        void run("Удаление", async () => {
          await call("Delete", selected, test);
          await refreshList();
          if (test) await select(selected);
          else create();
        }),
    });
  }
  function deletePublication() {
    setMenu(false);
    const id = selected;
    void run("Проверка публикации", async () => {
      const version = await call<string>("RemoteVersion", id);
      setConfirm({
        title: version ? "Удалить сборку с Repository?" : "Очистить статус публикации?",
        description: version
          ? `${local?.Metadata.name || remoteList.find(p=>p.metadata.id===id)?.metadata.name || id} · ${version}. Все опубликованные версии исчезнут с сервера. Локальная сборка и данные игроков останутся.`
          : "Сборки уже нет на сервере. Локальный статус публикации будет сброшен; файлы останутся.",
        run: () => void run("Удаление с Repository", async () => {
          if (dirty && !remoteSelected) await call("Save", id, draft);
          await call("DeletePublication", id, version);
          setRemoteList(items=>items.filter(p=>p.metadata.id!==id));
          await refreshList();
          if(remoteSelected) {setSelected("");setRemoteSelected(false);setLocal(undefined);setDraft(initial());}
          else await select(id);
          setMessage("Сборка снята с публикации");
        }),
      });
    });
  }
  const image = draft.Icon === "remove" ? "" : draft.Icon || local?.Icon;
  const cover = draft.Cover === "remove" ? "" : draft.Cover || local?.Cover;
  function pull() { setConfirm({title:"Заменить локальную сборку?",description:"Будет скачана последняя опубликованная версия. Локальные файлы и несохранённые настройки будут заменены; копия сохранённых файлов останется в .backups.",run:()=>void run("Синхронизация",async()=>{const backup=await call<string>("Pull",selected);await refreshList();await select(selected);setMessage("Резервная копия: "+backup);})}); }
  const folders = (local?.Folders || []).slice().sort();
  const published=remoteList.find(p=>p.metadata.id===selected);
  const publishedIDs=new Set(remoteList.map(p=>p.metadata.id));
  const localIDs=new Set(list.map(p=>p.id));
  const groups=[
    {label:"Локальные",items:list.filter(p=>!publishedIDs.has(p.id)),isRemote:false},
    {label:"Установленные",items:list.filter(p=>publishedIDs.has(p.id)),isRemote:false},
    {label:"Доступные",items:remoteList.filter(p=>!localIDs.has(p.metadata.id)).map(p=>p.metadata),isRemote:true},
  ];
  const foreign=!!local && local.Metadata.platform!==platform;
  function importPack(){
    const id=selected;
    void run("Загрузка сборки",async()=>{
      const p=await call<Local>("Import",id);
      await refreshList();await select(p.Metadata.id);setMessage("Сборка скачана");
    });
  }

  const progress = state?.Total
    ? Math.round((state.Current / state.Total) * 100)
    : 0;
  return (
    <main className="shell">
      <header>
        <button
          className="brand"
          onClick={() => void run("Обновление списка", refreshList)}
        >
          <span className="host-logo">
            {[
              "imgLogo",
              "imgVector",
              "imgGroup",
              "imgGroup1",
              "imgVector1",
              "imgVector2",
              "imgVector3",
              "imgGroup2",
            ].map((n) => (
              <img key={n} className={n} src={"/design/" + n + ".svg"} alt="" />
            ))}
          </span>
          <strong>
            ECLYPS <em>HOST</em>
          </strong>
        </button>
        <div className="drag" onDoubleClick={() => void call("ToggleFit")} />
        <Btn
          icon="gear"
          cls="control"
          disabled={disabled}
          title="Настройки"
          onClick={() => setSettings((v) => !v)}
        />
        <div className="window">
          <Btn
            icon="minus"
            cls="control"
            onClick={() => void Window.Minimise()}
            title="Свернуть"
          />
          <Btn
            icon="max"
            cls="control"
            onClick={() => void call("ToggleFit")}
            title="Развернуть"
          />
          <Btn
            icon="close"
            cls="control close"
            disabled={disabled}
            onClick={() => void Window.Close()}
            title="Закрыть"
          />
        </div>
      </header>
      <div className="body">
        <section className="workspace">
          {settings && config ? (
            <>
              <div className="heading">
                <h1>Настройки</h1>
                <Btn
                  icon="close"
                  cls="control"
                  onClick={() => setSettings(false)}
                  title="Закрыть настройки"
                />
              </div>
              <div className="settings-grid">
                <label>
                  Адрес Repository
                  <input
                    value={config.RepositoryURL}
                    onChange={(e) =>
                      setConfig({ ...config, RepositoryURL: e.target.value })
                    }
                  />
                </label>
                <label>
                  Ключ администратора
                  <input
                    type="password"
                    value={config.AdminKey}
                    onChange={(e) =>
                      setConfig({ ...config, AdminKey: e.target.value })
                    }
                  />
                </label>
                <label>
                  Никнейм для теста
                  <input
                    placeholder="Введите имя"
                    value={config.Username}
                    onChange={(e) =>
                      setConfig({ ...config, Username: e.target.value })
                    }
                  />
                </label>
                <label>
                  Оперативная память, ГБ
                  <input
                    type="number"
                    min="1"
                    value={config.RAMGiB}
                    onChange={(e) =>
                      setConfig({ ...config, RAMGiB: +e.target.value })
                    }
                  />
                </label>
                <label>
                  Сборщик мусора
                  <select
                    value={config.GC}
                    onChange={(e) =>
                      setConfig({ ...config, GC: e.target.value })
                    }
                  >
                    <option value="g1">G1GC</option>
                    <option value="zgc">Generational ZGC</option>
                  </select>
                </label>
                <label>
                  Дополнительные аргументы JVM
                  <textarea
                    rows={3}
                    value={(config.JVMArgs || []).join("\n")}
                    onChange={(e) =>
                      setConfig({
                        ...config,
                        JVMArgs: e.target.value.split("\n"),
                      })
                    }
                  />
                </label>
              </div>
              <div className="bottom">
                <Btn icon="reload" disabled={disabled} onClick={()=>void run("Проверка обновления Host",async()=>{const v=await call<string>("CheckUpdate");if(!v){setMessage("Host актуален");return}setConfirm({title:"Обновить Host до "+v+"?",description:"Будет скачан подписанный установщик. Локальные данные останутся.",run:()=>void run("Обновление Host",async()=>{await call("InstallUpdate")})})})}>Обновление Host</Btn>
                <Btn
                  icon="save"
                  cls="accent"
                  disabled={disabled}
                  onClick={() =>
                    void run("Сохранение настроек", async () => {
                      await call("SaveConfig", {
                        ...config,
                        JVMArgs: (config.JVMArgs || [])
                          .map((x) => x.trim())
                          .filter(Boolean),
                      });
                      setSettings(false);
                      await refreshRemote();
                      setMessage("Настройки сохранены");
                    })
                  }
                >
                  Сохранить
                </Btn>
              </div>
            </>
          ) : remoteSelected ? (
            <>
              <div className="heading"><h1>{published?.metadata.name || "Публикация недоступна"}</h1><span className="platform">{published?.metadata.platform || "Repository"}</span></div>
              {published ? <div className="remote-details">
                <div className="remote-art"><Icon name="download" size={38}/></div>
                <div><h2>Версия {published.metadata.version}</h2><p className="muted">Minecraft {published.metadata.minecraft_version} · NeoForge {published.metadata.loader_version}</p>
                <p>{published.file_count} файлов · {(published.pack_size/1024/1024/1024).toFixed(2)} ГБ</p></div>
                <p className="muted">Скачайте опубликованную сборку, чтобы редактировать её локально. Исходная версия на сервере не изменится.</p>
                {!published.prepared&&<p className="warning">В публикации нет подготовленных игровых файлов.</p>}
                {published.metadata.platform!==platform&&<p className="warning">Редактирование доступно, тестовый запуск — только на {published.metadata.platform}.</p>}
              </div>:<p className="muted">Обновите список или выберите другую сборку.</p>}
              <div className="bottom">
                <Btn icon="download" cls="accent" disabled={disabled||repositoryState!=="online"||!published?.prepared} onClick={importPack}>Скачать сборку</Btn>
                <div className="spacer"/>
                <Btn icon="trash" cls="red" disabled={disabled||repositoryState!=="online"||!published} onClick={deletePublication}>Удалить с Repository</Btn>
              </div>
            </>
          ) : (
            <>
              <div className="heading">
                <h1>{selected ? local?.Metadata.name : "Создать сборку"}</h1>
                <span className="platform">{local?.Metadata.platform || platform}</span>
              </div>
              <div className="editor">
                <div className="art-controls">
                  <label className="art-pick" title="Выбрать PNG">
                    {image ? <img src={image} alt="Иконка" /> : defaultArt()}
                    <input
                      type="file"
                      accept="image/png"
                      disabled={disabled}
                      onChange={(e) => chooseFile("Icon", e.target.files?.[0])}
                    />
                    <span>Иконка</span>
                  </label>
                  <div className="art-label">
                    {cover && <img className="cover-preview" src={cover} alt="Обложка" />}
                    <label className="upload-text">
                      <Icon name="image" size={16} />{" "}
                      {cover ? "Заменить обложку" : "Выбрать обложку"}
                      <input
                        type="file"
                        accept="image/png"
                        disabled={disabled}
                        onChange={(e) =>
                          chooseFile("Cover", e.target.files?.[0])
                        }
                      />
                    </label>
                    <button
                      className="muted text"
                      disabled={disabled}
                      onClick={() => edit({ Icon: "remove" })}
                    >
                      Сброс иконки
                    </button>
                    <button className="muted text" disabled={disabled} onClick={() => edit({Cover:"remove"})}>Сброс обложки</button>
                  </div>
                </div>
                <div className="fields">
                  <label>
                    Название
                    <input
                      placeholder="VE RUNE"
                      value={draft.Name}
                      disabled={disabled}
                      onChange={(e) => edit({ Name: e.target.value })}
                    />
                  </label>
                  <label>
                    Версия сборки
                    <input
                      value={draft.Version}
                      disabled={disabled || !!selected}
                      onChange={(e) => edit({ Version: e.target.value })}
                    />
                  </label>
                  <label>
                    Minecraft
                    <select
                      value={draft.Minecraft}
                      disabled={!!selected || disabled}
                      onChange={(e) => edit({ Minecraft: e.target.value })}
                    >
                      <option>1.21.1</option>
                    </select>
                  </label>
                  <label>
                    NeoForge
                    <input
                      list="loaders"
                      value={draft.Loader}
                      disabled={!!selected || disabled}
                      onChange={(e) => edit({ Loader: e.target.value })}
                    />
                    <datalist id="loaders">
                      {loaders.map((v) => (
                        <option key={v} value={v} />
                      ))}
                    </datalist>
                  </label>
                </div>
              </div>
              {selected ? (
                <>
                  <div className="section-title">
                    <h2>Папки сборки</h2>
                    <span>Обновление у игроков</span>
                  </div>
                  <div className="folders">
                    {folders.length === 0 ? (
                      <p className="muted">Добавьте файлы в папку сборки.</p>
                    ) : (
                      folders.map((name) => {
                        const allowed = ![
                          "saves",
                          "logs",
                          "crash-reports",
                          "screenshots",
                          "backups",
                          "immersivepanoramas",
                        ].includes(name.toLowerCase());
                        return (
                          <div className="folder-row" key={name}>
                            <Icon name="folder" />
                            <span>{name}</span>
                            <button
                              aria-label={"Синхронизация " + name}
                              title={
                                allowed
                                  ? "Обновлять файлы этой папки при обновлении"
                                  : "Личные данные не публикуются"
                              }
                              className={
                                "sync " +
                                (draft.UpdateDirs.includes(name) ? "on" : "")
                              }
                              disabled={!allowed || disabled}
                              onClick={() =>
                                edit({
                                  UpdateDirs: draft.UpdateDirs.includes(name)
                                    ? draft.UpdateDirs.filter((x) => x !== name)
                                    : [...draft.UpdateDirs, name],
                                })
                              }
                            >
                              <Icon name="sync" size={18} />
                            </button>
                          </div>
                        );
                      })
                    )}
                  </div>
                  <div className="statusline">
                    <span
                      className={
                        preview?.Conflict
                          ? "warning"
                          : preview?.Changed
                            ? "green"
                            : "muted"
                      }
                    >
                      {dirty
                        ? "Есть несохранённые изменения"
                        : !local?.Prepared
                          ? "Игровые файлы не подготовлены"
                          : preview?.Conflict
                            ? "Есть изменения для публикации"
                            : preview?.Changed
                              ? "Есть изменения для публикации"
                              : repositoryState === "online" && !published
                                ? "Готово к публикации"
                                : preview && published
                                  ? "Опубликовано"
                                  : repositoryState === "offline" ? "Repository недоступен" : "Готово к публикации"}
                    </span>
                    {preview?.Published && (
                      <span className="muted">
                        Repository: {preview.Published} · +{preview.Added} ~
                        {preview.Modified} −{preview.Removed}
                      </span>
                    )}
                  </div>
                  <div className="bottom">
                    <Btn
                      icon="upload"
                      cls="accent"
                      disabled={
                        disabled ||
                        !local?.Prepared ||
                        (!dirty && preview?.Changed === false && !!published)
                      }
                      onClick={() =>
                        void run("Публикация", async () => {
                          if (dirty) await call("Save", selected, draft);
                          await call("Publish", selected);
                          await refreshList();
                          await select(selected);
                          setMessage("Сборка опубликована");
                        })
                      }
                    >
                      Опубликовать
                    </Btn>
                    <Btn
                      icon="save"
                      disabled={disabled || !dirty}
                      onClick={() => void save()}
                    >
                      Сохранить
                    </Btn>
                    <Btn
                      icon={running ? "stop" : "play"}
                      cls={running ? "danger" : "play"}
                      disabled={
                        busy || (!running && (dirty || !local?.Prepared || foreign))
                      }
                      onClick={() =>
                        running
                          ? void run("Остановка", async () => {
                              await call("Stop");
                            })
                          : action("Play", "Запуск", false)
                      }
                    >
                      {running ? "Остановить" : "Играть"}
                    </Btn>
                    <div className="spacer" />
                    <Btn
                      icon="reload"
                      cls="square"
                      title="Проверить изменения"
                      disabled={disabled}
                      onClick={() =>
                        void run("Проверка", async () => {
                          const p=await call<Local>("GetPack",selected);
                          setLocal(p);
                          setPreview(p.Prepared ? await call<Preview>("Reload",selected):undefined);
                        })
                      }
                    />
                    <Btn icon="sync" cls="square" title="Скачать опубликованную сборку" disabled={disabled || !published || repositoryState!=="online"} onClick={pull}/>
                    <Btn
                      icon="folder"
                      cls="square"
                      title="Открыть папку сборки"
                      onClick={() =>
                        void call("OpenFolder", selected, false).catch((e) =>
                          setError(String(e)),
                        )
                      }
                    />
                    <div className={"more " + (menu ? "open" : "")}>
                      <Btn
                        icon={menu ? "close" : "more"}
                        cls="square"
                        title="Дополнительные действия"
                        disabled={disabled}
                        onClick={() => setMenu((x) => !x)}
                      />
                      {menu && (
                        <div className="menu">
                          <Btn icon="plus" onClick={()=>void run("Копирование",async()=>{if(dirty) await call("Save",selected,draft);const p=await call<Local>("Copy",selected);await refreshList();await select(p.Metadata.id);})}>Копировать сборку</Btn>
                          <Btn
                            icon="reload" disabled={foreign}
                            onClick={() => action("Prepare", "Подготовка игры")}
                          >
                            Подготовить игру и Java
                          </Btn>
                          <Btn
                            icon="sync" disabled={foreign || !local?.Prepared}
                            onClick={() =>
                              action("SyncTest", "Синхронизация теста")
                            }
                          >
                            Синхронизировать тест
                          </Btn>
                          <Btn
                            icon="folder"
                            disabled={!local?.Testing}
                            onClick={() =>
                              void call("OpenFolder", selected, true).catch(
                                (e) => setError(String(e)),
                              )
                            }
                          >
                            Открыть тестовую папку
                          </Btn>
                          <Btn
                            icon="trash"
                            disabled={!local?.Testing}
                            onClick={() => deletePack(true)}
                          >
                            Удалить тест
                          </Btn>
                          <Btn
                            icon="trash"
                            cls="red"
                            onClick={() => deletePack(false)}
                          >
                            Удалить локальную сборку
                          </Btn>
                          <Btn icon="trash" cls="red" disabled={repositoryState!=="online"} onClick={deletePublication}>
                            Удалить с Repository
                          </Btn>
                        </div>
                      )}
                    </div>
                  </div>
                </>
              ) : (
                <>
                  <div className="empty-explain">
                    Сборка будет создана локально. Файлы игры и NeoForge
                    подготовятся для вашей платформы.
                  </div>
                  <div className="bottom">
                    <Btn
                      icon="plus"
                      cls="accent"
                      disabled={
                        disabled ||
                        !draft.Name.trim() ||
                        !draft.Version.trim() ||
                        !draft.Loader.trim()
                      }
                      onClick={() =>
                        void run("Создание", async () => {
                          const p = await call<Local>("Create", draft);
                          await refreshList();
                          await select(p.Metadata.id);
                          setMessage("Сборка создана");
                        })
                      }
                    >
                      Создать
                    </Btn>
                  </div>
                </>
              )}
            </>
          )}
        </section>
        <aside>
          <div className="sidebar-head">
            <h2>Сборки</h2>
            <Btn
              icon="plus"
              title="Создать сборку"
              cls="create"
              disabled={disabled}
              onClick={() => navigate(()=>{setSettings(false);create();})}
            >
              Создать
            </Btn>
          </div>
          <div className="repository-state">
            <span className={"dot "+(repositoryState!=="online"?"yellow":"")}/>
            <span>{repositoryState==="online"?"Repository подключён":repositoryState==="checking"?"Подключение…":"Repository недоступен"}</span>
            <button title="Обновить каталог" disabled={busy} onClick={()=>void refreshRemote()}><Icon name="reload" size={16}/></button>
          </div>
          <div className="list">
            {groups.map(group=><section className="pack-category" key={group.label}>
              <h3>{group.label}<span>{group.items.length}</span></h3>
              {group.items.map(p=><button key={p.id} disabled={disabled}
                className={"item "+(selected===p.id?"selected":"")}
                onClick={()=>navigate(()=>{setSettings(false);if(group.isRemote)selectRemote(p.id);else void select(p.id).catch(e=>setError(String(e)));})}>
                <span className="item-mark"><Icon name={group.isRemote?"download":"folder"}/></span>
                <span><b>{p.name}</b><small>{p.version} · {p.platform||"legacy"}</small></span>
                {!group.isRemote&&group.label==="Установленные"&&remoteList.find(r=>r.metadata.id===p.id)?.metadata.version!==p.version&&<span className="remote-new" title="На сервере другая версия"/>}
              </button>)}
              {!group.items.length&&<p className="muted category-empty">Нет сборок</p>}
            </section>)}
          </div>
        </aside>
      </div>
      <footer>
        <span className={"dot " + (busy ? "yellow" : running ? "green" : "")} />
        <span>
          {working || state?.Busy || (running ? "Игра запущена" : "Готово")}
        </span>
        {busy && (
          <>
            <div className="progress">
              <i style={{ width: state?.Total ? progress + "%" : "25%" }} />
            </div>
            <span className="detail">{state?.Detail}</span>
            <Btn icon="close" cls="cancel" onClick={() => void call("Cancel")}>
              Отмена
            </Btn>
          </>
        )}
        <span className="spacer" />
        <span>HOST {version}</span>
      </footer>
      {confirm && (
        <div className="backdrop">
          <div className="dialog">
            <h2>{confirm.title}</h2>
            <p>{confirm.description}</p>
            <div className="dialog-actions">
              <Btn icon="close" onClick={() => setConfirm(undefined)}>
                Отмена
              </Btn>
              <Btn
                icon="check"
                cls="danger"
                onClick={() => {
                  const cb = confirm.run;
                  setConfirm(undefined);
                  cb();
                }}
              >
                Подтвердить
              </Btn>
            </div>
          </div>
        </div>
      )}
      {(error || message) && (
        <div className={"toast " + (error ? "red" : "")} role="status">
          {error || message}
          <button
            onClick={() => {
              setError("");
              setMessage("");
            }}
          >
            <Icon name="close" />
          </button>
        </div>
      )}
    </main>
  );
}

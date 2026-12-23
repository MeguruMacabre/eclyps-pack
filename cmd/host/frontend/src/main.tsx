import ReactDOM from "react-dom/client";
import App from "./App";
ReactDOM.createRoot(document.getElementById("root")!).render(<App />);

document.addEventListener("dragstart",e=>e.preventDefault());
document.addEventListener("selectstart",e=>{if (!(e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement)) e.preventDefault();});

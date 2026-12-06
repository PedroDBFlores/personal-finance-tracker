import { render } from "@solidjs/web";
import "./index.css";
import App from "./App";
import { initTheme } from "./theme";

initTheme();

const root = document.getElementById("root");

render(() => <App />, root!);

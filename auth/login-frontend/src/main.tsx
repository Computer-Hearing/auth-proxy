import { mount } from "./lib";

const root = document.getElementById("root");
if (!root) throw new Error("missing #root");

mount(root, {
  authBaseUrl: import.meta.env.VITE_AUTH_BASE_URL || "http://auth.localhost",
});

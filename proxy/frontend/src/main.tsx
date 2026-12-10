import { mount } from "./lib";

const root = document.getElementById("root");
if (!root) throw new Error("missing #root");

mount(root, {
  apiBaseUrl: import.meta.env.VITE_ADMIN_API_URL || "http://admin.localhost",
});

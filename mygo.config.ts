import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "ChristmasTree",
  identifier: "com.stardust.christmas-tree",
  version: "0.1.0",
  icon: "resources/icon.png",
  devUrl: "http://localhost:5174",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
});

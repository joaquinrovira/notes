import { createRequire } from "node:module";
import { existsSync, readdirSync } from "node:fs";
import { join, relative, sep } from "node:path";
import * as esbuild from "esbuild";

const require = createRequire(import.meta.url);
const pagesDir = join(process.cwd(), "src/pages");

function collectPages(dir) {
  if (!existsSync(dir)) return [];
  const results = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) {
      results.push(...collectPages(full));
    } else if (/\.(tsx|jsx)$/.test(entry.name)) {
      results.push(full);
    }
  }
  return results.sort();
}

const inertiaPagesPlugin = {
  name: "inertia-pages",
  setup(build) {
    build.onResolve({ filter: /^virtual:inertia-pages$/ }, () => ({
      path: "virtual:inertia-pages",
      namespace: "inertia-pages",
    }));

    build.onLoad({ filter: /.*/, namespace: "inertia-pages" }, () => {
      const files = collectPages(pagesDir);
      const imports = [];
      const entries = [];

      files.forEach((file, i) => {
        const rel = relative(pagesDir, file).split(sep).join("/");
        const name = rel.replace(/\.(tsx|jsx)$/, "");
        const ident = `Page${i}`;
        imports.push(`import ${ident} from ${JSON.stringify(file)};`);
        entries.push(`  ${JSON.stringify(name)}: ${ident},`);
      });

      const contents = [
        ...imports,
        "export const pages = {",
        ...entries,
        "};",
      ].join("\n");

      return { contents, loader: "js", resolveDir: process.cwd() };
    });
  },
};

const aliasBrowserServer = {
  name: "alias-react-dom-server-browser",
  setup(build) {
    build.onResolve({ filter: /^react-dom\/server$/ }, () => ({
      path: require.resolve("react-dom/server.browser"),
    }));
  },
};

const minify = process.env.MINIFY !== "0" && !process.argv.includes("--no-minify");

const common = {
  bundle: true,
  minify: minify,
  jsx: "automatic",
  target: "es2022",
  define: { "process.env.NODE_ENV": '"production"' },
};

const appBuild = () =>
  esbuild.build({
    ...common,
    entryPoints: ["src/app.tsx"],
    format: "esm",
    plugins: [inertiaPagesPlugin],
    outfile: "dist/app.js",
  });

const ssrBuild = () =>
  esbuild.build({
    ...common,
    entryPoints: ["src/ssr.tsx"],
    format: "iife",
    globalName: "InertiaSSR",
    platform: "browser",
    plugins: [aliasBrowserServer, inertiaPagesPlugin],
    outfile: "dist/ssr.js",
  });

const target = process.argv[2];

if (target === "app") {
  await appBuild();
} else if (target === "ssr") {
  await ssrBuild();
} else {
  await Promise.all([appBuild(), ssrBuild()]);
}
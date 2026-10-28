import index from "./folder/index.html";

Bun.serve({
  development: true,
  routes: { "/": index },
  fetch(req) {
    const url = new URL(req.url);
    return fetch(new Request("http://localhost:8080" + url.pathname + url.search, req));
  },
});

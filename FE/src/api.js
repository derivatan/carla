// fetchData GETs the given URL and returns the backend's { "data": ... }
// payload, throwing on a non-2xx response.
export async function fetchData(url) {
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`Request failed with status ${response.status}`);
  }
  const body = await response.json();
  return body.data;
}

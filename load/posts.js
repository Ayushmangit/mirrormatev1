// Authors create posts as fast as the API responds.
import http from "k6/http";
import { SharedArray } from "k6/data";

export { handleSummary } from "./summary.js";

const tokens = new SharedArray("authors", function () {
  return JSON.parse(open("/testdata/tokens.json"));
});

http.setResponseCallback(http.expectedStatuses(201));

export const options = {
  vus: Number(__ENV.VUS || 20),
  duration: "20s",
  summaryTrendStats: ["med", "p(99)"],
};

// Number of possible authors.
const authors = Number(__ENV.AUTHORS || 100000);

// First author ID to include.
const first = Number(__ENV.FIRST || 1);

export default function () {
  const id = first + Math.floor(Math.random() * authors);

  const author = tokens[id - 1];

  if (!author) {
    throw new Error(`No token found for author ID ${id}`);
  }

  http.post(
    `${__ENV.BASE_URL}/posts/`,
    JSON.stringify({ body: "a post from the load test" }),
    {
      headers: {
        Authorization: `Bearer ${author.token}`,
        "Content-Type": "application/json",
      },
    },
  );
}

//Authors post, as fast as the api answers.
import http from "k6/http";
export { handleSummary } from "./summary.js";
http.setResponseCallback(http.expectedStatuses(200));

export const options = {
  vus: Number(__ENV.VUS || 20),
  duration: "20s",
  summaryTrendStats: ["med", "p(99)"],
};

//Who posts: the authors biggest acc . left unset, it's anybody.
const authors = Number(__ENV.AUTHORS || 100000);
//FIRST is the biggest of them. First=199 starts just under th eline
const first = Number(__ENV.FIRST || 1);

export default function () {
  const id = first + Math.floor(Math.random() * authors);
  http.post(
    `${__ENV.BASE_URL}/posts`,
    JSON.stringify({ body: "a post from the load test" }),
    {
      headers: {
        Authorization: `Bearer seed-token-${id}`,
        "Content-Type": "application/json",
      },
    },
  );
}

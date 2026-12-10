import http from "k6/http";
import { SharedArray } from "k6/data";

export { handleSummary } from "./summary.js";

const readers = new SharedArray("readers", function () {
  return JSON.parse(open("../../testdata/tokens.json"));
});

http.setResponseCallback(http.expectedStatuses(200));

export const options = {
  vus: Number(__ENV.VUS || 20),
  duration: "20s",
  summaryTrendStats: ["med", "p(99)"],
};

export default function () {
  const reader = readers[Math.floor(Math.random() * readers.length)];

  http.get(`${__ENV.BASE_URL}/feed/`, {
    headers: {
      Authorization: `Bearer ${reader.token}`,
    },
  });
}

import type { DataEnvelope, FeedPage } from "../types/api";
import { http } from "./http";

export const feedService = {
  list: async (limit = 20, cursor?: number): Promise<FeedPage> => {
    const response = await http.get<DataEnvelope<{ page: FeedPage }>>(
      "/feed/",
      {
        params: {
          limit,
          ...(cursor !== undefined ? { cursor } : {}),
        },
      },
    );

    return response.data.data.page;
  },
};

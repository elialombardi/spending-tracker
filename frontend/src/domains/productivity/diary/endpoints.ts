export const endpoints = {
  diary: {
    entries: "/api/diary/entries",
    entry: (date: string) => `/api/diary/entries/${date}`,
  },
};

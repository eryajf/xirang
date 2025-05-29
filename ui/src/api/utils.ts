export const baseUrlApi = (url: string): string => {
  return process.env.NODE_ENV === "development"
    ? `http://localhost:8888/api${url}`
    : `http://localhost:8888/api${url}`;
};

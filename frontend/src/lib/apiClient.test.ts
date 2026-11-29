import { getApiBaseUrl } from "./apiClient";

describe("getApiBaseUrl", () => {
  const original = process.env.NEXT_PUBLIC_API_BASE_URL;

  afterEach(() => {
    process.env.NEXT_PUBLIC_API_BASE_URL = original;
  });

  it("returns NEXT_PUBLIC_API_BASE_URL", () => {
    process.env.NEXT_PUBLIC_API_BASE_URL = "http://api.example.test";

    expect(getApiBaseUrl()).toBe("http://api.example.test");
  });

  it("throws instead of falling back to a hard-coded URL when unset", () => {
    delete process.env.NEXT_PUBLIC_API_BASE_URL;

    expect(() => getApiBaseUrl()).toThrow("NEXT_PUBLIC_API_BASE_URL is not set");
  });
});

import { expect, test } from "@playwright/test";

test("hover prepares Explore without navigating or issuing a second request on click", async ({
  page,
}) => {
  await page.goto("/today");
  await page.waitForLoadState("networkidle");
  const explore = page.locator('header nav a[href="/explore"]');
  let reads = 0;
  page.on("request", (request) => {
    if (new URL(request.url()).pathname === "/explore/__data.json") reads++;
  });
  await explore.hover();
  await expect.poll(() => reads).toBe(1);
  await expect(page).toHaveURL(/\/today$/);
  await explore.click();
  await expect(page.getByRole("heading", { name: "Explore" })).toBeVisible();
  await expect(page.locator("a.item")).toHaveCount(25);
  expect(reads).toBe(1);
  // Skipping offscreen layout must not make the last item unreachable.
  const last = page.locator("a.item").last();
  await last.focus();
  await expect(last).toBeInViewport();
  await expect(last.locator(".tile use")).toHaveAttribute("href", "#row-code");
  expect(
    await last
      .locator(".tile use")
      .evaluate((icon) => icon.getBoundingClientRect().width),
  ).toBeGreaterThan(0);
  const title = await last.locator("h3").innerText();
  await last.press("Enter");
  await expect(page.locator("h1")).toHaveText(title);
});

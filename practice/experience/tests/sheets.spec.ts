import { test, expect } from "@playwright/test";

test("sheet check-off shares one schedule and preserves all four lists", async ({
  page,
}) => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Revision 50" }),
  ).toBeVisible();
  const menu = page.getByRole("navigation", { name: "Practice sheets" });
  await expect(menu.locator("a")).toHaveCount(4);
  for (const total of [50, 359, 449, 203])
    await expect(
      menu.getByText("0 / " + total + " solved", { exact: true }),
    ).toBeVisible();
  await page
    .getByRole("button", { name: "Mark solved · Two Sum", exact: true })
    .click();
  await expect(page.getByRole("status")).toContainText("Next review");
  await expect(menu.getByText("1 / 50 solved")).toBeVisible();
  await expect(menu.getByText("1 / 359 solved")).toBeVisible();
  await menu.getByRole("link", { name: /Striver/ }).click();
  await expect(
    page.getByRole("link", { name: "Solved · 2Sum Problem", exact: true }),
  ).toBeVisible();
  await page.getByRole("link", { name: "2Sum Problem", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Two Sum" })).toBeVisible();
  await page.getByRole("textbox").fill("Shared note");
  await page.getByRole("button", { name: "Save note" }).click();
  await expect(page.getByText("Note saved", { exact: true })).toBeVisible();
  await page.getByRole("link", { name: "Back to sheet" }).click();
  await expect(
    page.getByRole("heading", { name: "Striver’s SDE Sheet" }),
  ).toBeVisible();
  await menu.getByRole("link", { name: /Revision 50/ }).click();
  await page.getByRole("link", { name: "Notes for Two Sum" }).click();
  await expect(page.getByRole("textbox")).toHaveValue("Shared note");
  await page.goto("/reviews");
  await expect(page).toHaveURL(/\/today$/);
  await expect(page.getByText("Reviews up to date")).toBeVisible();
  await expect(page.getByText("Two Sum", { exact: true })).toHaveCount(0);
  await expect(page.getByText("Upcoming reviews")).toHaveCount(0);
  await page.goto("/sheets?sheet=revision");
  await page.getByRole("button", { name: "Use for Today" }).click();
  await expect(
    page.getByRole("heading", { name: "Today’s practice" }),
  ).toBeVisible();
  await expect(page.locator(".item")).toHaveCount(2);
  await expect(page.locator(".item").first()).toContainText(
    "Best Time to Buy and Sell Stock",
  );
  await expect(page.locator(".item").last()).toContainText("Maximum Subarray");
  await page.reload();
  await expect(page.locator(".item").first()).toContainText("Best Time");
});

test("mobile sheet topic, filtering, linked practice and daily source", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/sheets");
  await page.getByLabel("Switch sheets").selectOption("babbar");
  await expect(
    page.getByRole("heading", { name: "Love Babbar 450" }),
  ).toBeVisible();
  await page.getByLabel("Topic", { exact: true }).selectOption("Graphs");
  await expect(page).toHaveURL(/topic=Graphs/);
  await expect(page.locator(".problem")).toHaveCount(20);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(page).toHaveURL(/page=2/);
  await page.getByLabel("Switch sheets").selectOption("patterns");
  await expect(
    page.getByRole("heading", { name: "DSA Patterns" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Edit plan" }).click();
  await expect(page.getByLabel("Coding source")).toHaveValue("patterns");
  await page.getByLabel("Coding topic").selectOption("Two Pointers");
  await page.getByRole("button", { name: "Save plan" }).click();
  await expect(page.locator(".item").first()).toContainText("Two Sum II");
  await page.goto("/sheets?sheet=revision&topic=Arrays");
  await page.getByLabel("Progress filter").selectOption("solved");
  await expect(page.getByText("No matching problems")).toBeVisible();
  await page.getByRole("link", { name: "Show the full sheet" }).click();
  await expect(page.getByLabel("Topic", { exact: true })).toHaveValue("*");
  await expect(page.locator(".problem")).toHaveCount(20);
  await page.getByRole("searchbox").fill("Koko");
  await page.getByRole("button", { name: "Apply" }).click();
  await expect(page).toHaveURL(/q=Koko/);
  await expect(page.locator(".problem")).toHaveCount(1);
  await expect(page.locator(".problem")).toContainText("Koko Eating Bananas");
});

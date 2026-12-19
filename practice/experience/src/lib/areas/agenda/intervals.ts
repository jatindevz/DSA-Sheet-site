// Days between successive unaided recalls, starting with the first solve.
// The scheduler supplies the actual due date, including retries and resets.
export const reviewDays = [3, 7, 14, 30] as const;

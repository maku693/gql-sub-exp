import { minLength, object, pipe, string } from "valibot";

export const TaskSchema = object({ title: pipe(string(), minLength(1)) });

import type {InputHTMLAttributes} from "react";
import {Input} from "./input";

export function GlassInput(props: InputHTMLAttributes<HTMLInputElement>) {
  return <Input {...props} />;
}

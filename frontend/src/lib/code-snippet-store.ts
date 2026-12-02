import { create } from "zustand";

export type CodeLanguage = "python" | "go" | "typescript";

type CodeSnippetStore = {
  language: CodeLanguage;
  code: string;
  setLanguage: (language: CodeLanguage) => void;
  setCode: (code: string) => void;
};

export const useCodeSnippetStore = create<CodeSnippetStore>()((set) => ({
  language: "typescript",
  code: "",
  setLanguage: (language) => set({ language }),
  setCode: (code) => set({ code }),
}));

import {
  createContext,
  useEffect,
  useState,
  useCallback,
  type ReactNode,
} from "react";
import { type Theme, themes } from "~/styles/themes.css";
import { themeVars } from "~/styles/vars.css";
import { useAppContext } from "./AppProvider";

interface ThemeContextValue {
  themeName: string;
  theme: Theme;
  setTheme: (theme: string) => void;
  resetTheme: () => void;
  setCustomTheme: (theme: Theme) => void;
  getCustomTheme: () => Theme | undefined;
}

const ThemeContext = createContext<ThemeContextValue | undefined>(undefined);

function toKebabCase(str: string) {
  return str.replace(/[A-Z]/g, (m) => "-" + m.toLowerCase());
}

function applyCustomThemeVars(theme: Theme) {
  const root = document.documentElement;
  for (const [key, value] of Object.entries(theme)) {
    if (key === "name") continue;
    root.style.setProperty(`--color-${toKebabCase(key)}`, value);
  }
}

function clearCustomThemeVars() {
  for (const cssVar of Object.values(themeVars)) {
    document.documentElement.style.removeProperty(cssVar);
  }
}

function getStoredCustomTheme(key: string): Theme | undefined {
  const themeStr = localStorage.getItem(key);
  if (!themeStr) return undefined;
  try {
    const parsed = JSON.parse(themeStr);
    const { name, ...theme } = parsed;
    return theme as Theme;
  } catch {
    return undefined;
  }
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const { defaultTheme, user } = useAppContext();
  const themeKey = user ? `theme_u${user.id}` : "theme";
  const customThemeKey = user ? `custom-theme_u${user.id}` : "custom-theme";

  const initialTheme = localStorage.getItem(themeKey) ?? defaultTheme;
  //keep a saved custom theme on reload instead of falling back to the default
  const hasCustomTheme =
    initialTheme === "custom" &&
    getStoredCustomTheme(customThemeKey) !== undefined;
  const [themeName, setThemeName] = useState(
    themes[initialTheme] || hasCustomTheme ? initialTheme : defaultTheme,
  );
  const [currentTheme, setCurrentTheme] = useState<Theme>(() => {
    if (initialTheme === "custom") {
      const customTheme = getStoredCustomTheme(customThemeKey);
      return customTheme || themes[defaultTheme];
    }
    return themes[initialTheme] || themes[defaultTheme];
  });

  const setTheme = (newThemeName: string) => {
    setThemeName(newThemeName);
    if (newThemeName === "custom") {
      const customTheme = getStoredCustomTheme(customThemeKey);
      if (customTheme) {
        setCurrentTheme(customTheme);
      } else {
        // Fallback to default theme if no custom theme found
        setThemeName(defaultTheme);
        setCurrentTheme(themes[defaultTheme]);
      }
    } else {
      const foundTheme = themes[newThemeName];
      if (foundTheme) {
        localStorage.setItem(themeKey, newThemeName);
        setCurrentTheme(foundTheme);
      } else {
        setTheme(defaultTheme);
      }
    }
  };

  const resetTheme = () => {
    setThemeName(defaultTheme);
    localStorage.removeItem(themeKey);
    setCurrentTheme(themes[defaultTheme]);
  };

  const setCustomTheme = useCallback(
    (customTheme: Theme) => {
      localStorage.setItem(customThemeKey, JSON.stringify(customTheme));
      applyCustomThemeVars(customTheme);
      setThemeName("custom");
      localStorage.setItem(themeKey, "custom");
      setCurrentTheme(customTheme);
    },
    [themeKey, customThemeKey],
  );

  const getCustomTheme = (): Theme | undefined => {
    return getStoredCustomTheme(customThemeKey);
  };

  useEffect(() => {
    const root = document.documentElement;

    root.setAttribute("data-theme", themeName);
    //custom themes aren't in themes, so use the applied theme
    localStorage.setItem("bgcolor", currentTheme.bg);

    if (themeName === "custom") {
      applyCustomThemeVars(currentTheme);
    } else {
      clearCustomThemeVars();
    }
  }, [themeName, currentTheme]);

  return (
    <ThemeContext.Provider
      value={{
        themeName,
        theme: currentTheme,
        setTheme,
        resetTheme,
        setCustomTheme,
        getCustomTheme,
      }}
    >
      {children}
    </ThemeContext.Provider>
  );
}

export { ThemeContext };

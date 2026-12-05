using System;
using System.IO;
using System.Text;
using System.Collections.Generic;
using System.Linq;

public class CPHInline
{
    private string TrimString(string s)
    {
        char[] validChars =
        {
            'r',
            'o',
            'y',
            'g',
            'b',
            'v'
        };
        int right = s.Length - 1;
        while (right >= 0 && !validChars.Contains(s[right]))
        {
            right--;
        }

        if (right <= 0)
        {
            return "";
        }

        int left = 0;
        while (left <= right && s[left] == '?')
        {
            left++;
        }

        return s.Substring(left, right - left + 1);
    }

    private Dictionary<char, List<int>> Assort(string s)
    {
        var dict = new Dictionary<char, List<int>>();
        for (int x = 0; x < s.Length; x++)
        {
            char c = s[x];
            if (c == '?')
                continue;
            if (dict.TryGetValue(c, out List<int> dictArray))
            {
                dictArray.Add(x);
            }
            else
            {
                dict[c] = new List<int>()
                {
                    x
                };
            }
        }

        return dict;
    }

    private string FormatDict(Dictionary<char, List<int>> d)
    {
        int maxNum = 0;
        foreach (KeyValuePair<char, List<int>> entry in d)
        {
            foreach (int i in entry.Value)
            {
                if (i > maxNum)
                {
                    maxNum = i;
                }
            }
        }

        char[] res = (new String('?', maxNum + 1)).ToArray();
        foreach (KeyValuePair<char, List<int>> entry in d)
        {
            foreach (int i in entry.Value)
            {
                res[i] = entry.Key;
            }
        }

        return new String(res);
    }

    private int FindP(Dictionary<char, List<int>> d, int ceiling)
    {
        CPH.LogInfo($"FORMAT: {FormatDict(d)}");
        int p = 1;
        while (true)
        {
            CPH.LogInfo($"Currently testing P: {p}");
            if (p >= ceiling) {
                CPH.LogInfo("THRESHOLD EXCEEDED");
                break;
            }
            bool valid = true;

            Dictionary<int, char> e = new();

            // d = fixed keys
            foreach (KeyValuePair<char, List<int>> entry in d)
            {
                // entry.Key char | entry.Value List<int>
                foreach (int i in entry.Value)
                {
                    int slot = i % p;
                    if (e.TryGetValue(slot, out char c))
                    {
                        if (c != entry.Key)
                        {
                            CPH.LogInfo($"Conflicting keys | c: {c} , entry.Key: {entry.Key}");
                            valid = false;
                            break;
                        }
                    }
                    else
                    {
                        e[slot] = entry.Key;
                    }

                }

                if (!valid)
                {
                    p++;
                    break;
                }
            }

            if (valid)
            {
                break;
            }
        }

        CPH.LogInfo($"P: {p}");
        return p;
    }

    public bool Execute()
    {
        string filePath = @"C:\Users\ryanl\Desktop\programming_desktop\advent_of_code\2026\04\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        contents = contents.Replace("\r", "");
        string[] lines = contents.Split(new[] { '\n' });
        lines = lines.Take(lines.Count() - 1).ToArray();
        string line = String.Join("", lines);
        line = line.Replace("\n", "");

        // trim the edges
        string trimmed = TrimString(line);
        // assort into dictionary of different arrays
        Dictionary<char, List<int>> d = Assort(trimmed);
        // find the p value that satisfies
        int p = FindP(d, trimmed.Length);

        CPH.SendMessage($"answer: {p}");
        return true;
    }
}

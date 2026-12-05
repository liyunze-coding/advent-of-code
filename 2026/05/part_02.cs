using System;
using System.IO;
using System.Text;
using System.Collections.Generic;
using System.Linq;
using System.Text.RegularExpressions;

public class CPHInline
{
    private int Append(int original, int number)
    {
        int res = original * 10 + number;
        if (res > 9999)
        {
            return original;
        }
        return res;
    }

    private int Multiply(int original, int number)
    {
        int res = original * number;
        if (res > 9999)
        {
            return original;
        }
        return res;
    }

    private int Divide(int original, int number)
    {
        return original / number;
    }

    private int Replace(int original, int before, int after)
    {
        // convert to string
        string originalStr = original.ToString();
        string beforeStr = before.ToString();
        string afterStr = after.ToString();
        originalStr = originalStr.Replace(beforeStr, afterStr);
        // convert back to int
        if (Int32.TryParse(originalStr, out int res))
        {
            return res;
        }

        return 0;
    }

    private int Octal(int original)
    {
        List<int> remainders = new();
        while (true)
        {
            int remainder = original % 8;
            remainders.Add(remainder);
            original /= 8;
            if (original == 0)
            {
                break;
            }
        }

        int res = remainders[0];
        for (int i = 1; i < remainders.Count; i++)
        {
            res += (int)Math.Pow(10, i) * remainders[i];
        }

        if (res > 9999)
        {
            return original;
        }

        return res;
    }

    private int Backspace(int original)
    {
        return original / 10;
    }

    private string ButtonToString(string s)
    {
        string appendRegex = @"\[(?<num>[0-9])\]";
        string multiplyRegex = @"\[\*(?<num>[0-9])\]";
        string divideRegex = @"\[\/(?<num>[0-9])\]";
        string replaceRegex = @"\[(?<num1>[0-9])\-\>(?<num2>[0-9])\]";
        string octRegex = @"\[oct\]";
        string bkspRegex = @"\[bksp\]";
        if (Regex.IsMatch(s, appendRegex))
        {
            Match m = Regex.Match(s, appendRegex);
            string num = m.Groups["num"].Value;
            return $"A{num}";
        }
        else if (Regex.IsMatch(s, multiplyRegex))
        {
            Match m = Regex.Match(s, multiplyRegex);
            string num = m.Groups["num"].Value;
            return $"M{num}";
        }
        else if (Regex.IsMatch(s, divideRegex))
        {
            Match m = Regex.Match(s, divideRegex);
            string num = m.Groups["num"].Value;
            return $"D{num}";
        }
        else if (Regex.IsMatch(s, replaceRegex))
        {
            Match m = Regex.Match(s, replaceRegex);
            string num1 = m.Groups["num1"].Value;
            string num2 = m.Groups["num2"].Value;
            return $"R{num1}-{num2}";
        }
        else if (Regex.IsMatch(s, octRegex))
        {
            return "O";
        }
        else if (Regex.IsMatch(s, bkspRegex))
        {
            return "B";
        }

        return "";
    }

    private void DisplayHashSetList(List<HashSet<int>> hsList)
    {
        CPH.LogInfo("HashSet:");
        for (int i = 0; i < hsList.Count; i++)
        {
            HashSet<int> hs = hsList[i];
            CPH.LogInfo($"   {i}:");
            foreach (int h in hs)
            {
                CPH.LogInfo($"      - {h}");
            }
        }
    }

    private void DisplayHashSet(HashSet<int> hs)
    {
        CPH.LogInfo("HS");
        foreach (int h in hs)
        {
            CPH.LogInfo($"  o {h}");
        }
    }

    private int PushButton(int original, string button)
    {
        if (button[0] == 'A')
        {
            string numString = button.Substring(1);
            Int32.TryParse(numString, out int n);
            return Append(original, n);
        }
        else if (button[0] == 'M')
        {
            string numString = button.Substring(1);
            Int32.TryParse(numString, out int n);
            return Multiply(original, n);
        }
        else if (button[0] == 'D')
        {
            string numString = button.Substring(1);
            Int32.TryParse(numString, out int n);
            return Divide(original, n);
        }
        else if (button[0] == 'R')
        {
            string numsString = button.Substring(1);
            string[] nums = numsString.Split('-');
            string numString0 = nums[0];
            string numString1 = nums[1];
            Int32.TryParse(numString0, out int num1);
            Int32.TryParse(numString1, out int num2);
            return Replace(original, num1, num2);
        }
        else if (button[0] == 'O')
        {
            return Octal(original);
        }
        else if (button[0] == 'B')
        {
            return Backspace(original);
        }

        return 0;
    }

    public bool Execute()
    {
        string filePath = @"\advent_of_code\2026\05\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        contents = contents.Replace("\r", "");
        string[] lines = contents.Split('\n');
        lines = lines.Take(lines.Count() - 1).ToArray();
        // split input by space
        string[] buttons = lines[0].Split(' ');
        // use regex to convert into easily parseable strings
        // A9 M9 D2 R1-9 O B
        List<string> buttonStrings = new();
        foreach (string b in buttons)
        {
            buttonStrings.Add(ButtonToString(b));
        }

        // find out the sum of distinct numbers that pressing 3 buttons produces
        List<HashSet<int>> breadths = new()
        {
            new()
            {
                0
            }
        }; // distinct numbers, to be summed later
        // Let's do BFS approach
        // get all the possible numbers from the first breadth
        int i = 0;
        while (true)
        {
            if (i == 0)
            {
                // press the different buttons, preferably the ones that start with A
                // iterate through the list, find the ones that start with A, push it
                foreach (string button in buttonStrings)
                {
                    int n = PushButton(0, button);
                    breadths[0].Add(n);
                }
            }
            else
            {
                HashSet<int> newBreadth = new();
                // based on previous hashsets, let's press more buttons
                foreach (int num in breadths[i - 1])
                {
                    foreach (string button in buttonStrings)
                    {
                        // CPH.LogInfo($"i: {i} | num: {num} | button: {button}");
                        int n = PushButton(num, button);
                        // CPH.LogInfo($"{num} + {button} -> {n}");
                        newBreadth.Add(n);
                    }
                }

                // DisplayHashSet(newBreadth);
                if (newBreadth.SetEquals(breadths[i-1]))
                {
                    break;
                }

                breadths.Add(newBreadth);
            }
            i++;
        }

        DisplayHashSetList(breadths);
        // combine all the breadths together into a single hashset
        HashSet<int> bigHashSet = new();
        foreach (HashSet<int> h in breadths)
        {
            bigHashSet.UnionWith(h);
        }

        DisplayHashSet(bigHashSet);
        // sum it all up together
        int res = 0;
        foreach (int k in bigHashSet)
        {
            res += k;
        }

        CPH.SendMessage($"Day 5 part 2: {res}");
        return true;
    }
}

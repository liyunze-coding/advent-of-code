using System;
using System.IO;
using System.Text;
using System.Collections.Generic;
using System.Linq;

public class CPHInline
{
    public bool Execute()
    {
        string filePath = @"C:\Users\ryanl\Desktop\programming_desktop\advent_of_code\2026\02\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string[] lines = File.ReadAllText(filePath).Split(new[] { '\n' });
        string line = lines[0];
        // r o y g b v
        char current = 'r';
        int steps = 0;
        var charDict = new Dictionary<char, int>()
        {
            {
                'r',
                0
            },
            {
                'o',
                1
            },
            {
                'y',
                2
            },
            {
                'g',
                3
            },
            {
                'b',
                4
            },
            {
                'v',
                5
            }
        };
        // sort the line: r -> v -> b -> g -> y -> o
        var listLine = line.ToCharArray().ToList<char>().OrderBy(i => i == 'o').ThenBy(i => i == 'y').ThenBy(i => i == 'g').ThenBy(i => i == 'b').ThenBy(i => i == 'v').ThenBy(i => i == 'r');
        foreach (char c in listLine)
        {
            if (!charDict.ContainsKey(c))
            {
                continue;
            }

            if (current == c)
            {
                steps += 6;
            }
            else if (charDict[current] < charDict[c])
            {
                // see if current < c
                steps += charDict[c] - charDict[current];
            }
            else
            {
                steps += charDict[c] - charDict[current] + 6;
            }

            current = c;
        }

        CPH.SendMessage($"Total steps: {steps}");
        return true;
    }
}

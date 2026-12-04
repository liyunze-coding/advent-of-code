using System;
using System.IO;
using System.Text;
using System.Collections.Generic;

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

        string line = File.ReadAllText(filePath);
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
        foreach (char c in line)
        {
			if (!charDict.ContainsKey(c)) {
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

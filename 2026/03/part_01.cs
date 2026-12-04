using System;
using System.IO;
using System.Text;
using System.Collections.Generic;
using System.Linq;

public class CPHInline
{
    public bool Execute()
    {
        string filePath = @"C:\Users\ryanl\Desktop\programming_desktop\advent_of_code\2026\03\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        string[] grid = contents.Split(new[] { '\n' });
        int[] topLeft = [];
        // int[] topRight = [];
        int gridHeight = grid.Length - 1;
        int gridLength = grid[0].Length;
        int res = 0;
        for (int y = 0; y < gridHeight; y++)
        {
            List<int> rowHashes = new();
            for (int x = 0; x < gridLength; x++)
            {
                if (grid[y][x] == '#')
                {
                    rowHashes.Add(x);
                }
            }

            // O(n^2) on the # row
            for (int topLeftN = 0; topLeftN < rowHashes.Count - 1; topLeftN++)
            {
                for (int topRightN = topLeftN + 1; topRightN < rowHashes.Count; topRightN++)
                {
                    int topLeftX = rowHashes[topLeftN];
                    int topRightX = rowHashes[topRightN];
                    int length = topRightX - topLeftX + 1;
                    int newY = y + length - 1;
                    // height check
                    if (newY >= gridHeight)
                    {
                        continue;
                    }

                    if (grid[newY][topLeftX] == '#' && grid[newY][topRightX] == '#')
                    {
                        res += 1;
                    }
                }
            }
        }

        CPH.SendMessage($"Total count: {res}");
        return true;
    }
}

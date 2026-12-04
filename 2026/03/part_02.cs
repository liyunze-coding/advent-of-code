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
        // 1. compile list of vectors
        // 2. try to make a square with each vectors
        List<int[]> coordinates = new();
        for (int y = 0; y < gridHeight; y++)
        {
            for (int x = 0; x < gridLength; x++)
            {
                if (grid[y][x] == '#')
                {
                    coordinates.Add([x, y]);
                }
            }
        }

        HashSet<string> usedSets = new();
        for (int c1 = 0; c1 < coordinates.Count - 1; c1++)
        {
            for (int c2 = c1 + 1; c2 < coordinates.Count; c2++)
            {
                int[] coords1 = [coordinates[c1][0], coordinates[c1][1]];
                int[] coords2 = [coordinates[c2][0], coordinates[c2][1]];
                int[] vector = [coords2[0] - coords1[0], coords2[1] - coords1[1]];
                // apply vector to coordinates 3 and 4
                int[] coords3 = [coords2[0] - vector[1], coords2[1] + vector[0]];
                int[] coords4 = [coords3[0] - vector[0], coords3[1] - vector[1]];
                if ((coords3[0] < 0 || coords3[1] < 0 || coords4[0] < 0 || coords4[1] < 0) || (coords3[0] >= gridLength || coords3[1] >= gridHeight || coords4[0] >= gridLength || coords4[1] >= gridHeight))
                {
                    continue;
                }
                else if (grid[coords3[1]][coords3[0]] == '#' && grid[coords4[1]][coords4[0]] == '#')
                {
                    res++;
                }
            }
        }

        CPH.SendMessage($"Total count: {res / 2}");
        return true;
    }
}

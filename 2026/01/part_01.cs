using System;
using System.IO;
using System.Text;
using System.Collections.Generic;

public class CPHInline
{
    public bool Execute()
    {
        string filePath = @"C:\Users\ryanl\Desktop\programming_desktop\advent_of_code\2026\01\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        string[] lines = contents.Split(new[] { '\n' });
        // CREATE FREQUENCY DICT
        var dict = new Dictionary<string, int>();
        foreach (string s in lines)
        {
            if (dict.ContainsKey(s))
            {
                dict[s] += 1;
            }
            else
            {
                dict[s] = 1;
            }
        }

        // FIND THE 3 MOST COMMON ONES
        int first = 0;
        int second = 0;
        int third = 0;
        int first_pos = 0;
        int second_pos = 0;
        int third_pos = 0;
        foreach (var item in dict)
        {
            if (!Int32.TryParse(item.Key, out int j))
            {
                continue;
            }

            int i = item.Value;
            if (i >= first)
            {
                third = second;
                second = first;
                first = i;
                third_pos = second_pos;
                second_pos = first_pos;
                first_pos = j;
            }
            else if (i >= second)
            {
                third = second;
                second = i;
                third_pos = second_pos;
                second_pos = j;
            }
            else if (i >= third)
            {
                third = i;
                third_pos = j;
            }
        }

		CPH.SendMessage($"{first_pos} x {second_pos} x {third_pos} = {first_pos * second_pos * third_pos}");
        // CPH.SendMessage($"{ans1} x {ans2} x {ans3} = {ans1 * ans2 * ans3}");
        return true;
    }
}

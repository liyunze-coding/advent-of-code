using System;
using System.IO;
using System.Collections.Generic;
using System.Linq;
using System.Text;

public class CPHInline
{
    public List<string> ParseLine(string line)
    {
        // only value no key
        List<string> tokens = line.Split(' ').ToList();
        tokens.RemoveAt(1);
        tokens.RemoveAt(0);
        List<string> result = new();
        if (tokens.Contains("at"))
        {
            result.Add("AT");
            // parse string with ,
            string[] coordinates = tokens[1].Split(',');
            result.Add(coordinates[0]);
            result.Add(coordinates[1]);
        }
        else if (tokens.Contains("from"))
        {
            result.Add("FROM");
            result.Add(tokens[2]);
            // parse -x,+y
            string[] vector = tokens[0].Split(',');
            result.Add(vector[0]);
            result.Add(vector[1]);
        }
        else if (tokens.Contains("between"))
        {
            result.Add("BETWEEN");
            result.Add(tokens[1]);
            result.Add(tokens[3]);
        }

        return result;
    }

    private List<int> Between(List<int> coordsA, List<int> coordsB)
    {
        int betweenX = (coordsA[0] + coordsB[0]) / 2;
        int betweenY = (coordsA[1] + coordsB[1]) / 2;
        return new()
        {
            betweenX,
            betweenY
        };
    }

    public bool Execute()
    {
        string filePath = @"\advent_of_code\2026\07\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        contents = contents.Replace("\r", "");
        string[] lines = contents.Split('\n').Where(l => !string.IsNullOrWhiteSpace(l)).ToArray();
        Dictionary<string, int> objectLineNumber = new(); // object -> line number
        for (int i = 0; i < lines.Length; i++)
        {
            string line = lines[i];
            string firstWord = line.Split(' ')[0];
            objectLineNumber[firstWord] = i;
        }

        // A: AT 10606 13707
        // B: FROM A +17 -161
        // C: FROM D -91 +60
        // E: AT 10379 13888
        // G: FROM H +0 -0
        // SHOVEL: BETWEEN F C
        // F: AT 9960 13817
        // D: BETWEEN E B
        // AT, FROM, BETWEEN
        // object
        Dictionary<string, List<string>> objectInstructions = new(); // knowns' instructions
        string key = "SHOVEL";
        List<string> unknowns = new()
        {
            key
        };
        Dictionary<string, List<int>> coordinates = new(); // object -> x, y
        while (unknowns.Count > 0)
        {
            string lastElement = unknowns[unknowns.Count - 1];
            CPH.LogInfo($"Analysing element: {lastElement}");
            int currentLineNumber = objectLineNumber[lastElement]; // get number of LAST element in unknowns
            string currentLine = lines[currentLineNumber];
            List<string> objectInstruction = ParseLine(currentLine);
            objectInstructions[lastElement] = objectInstruction;
            CPH.LogInfo($"Object Instruction: {String.Join(" ", objectInstruction)}");
            // parse the instruction, updating unknowns, coordinates
            if (objectInstruction[0] == "AT")
            {
                int objectX = Int32.Parse(objectInstruction[1]);
                int objectY = Int32.Parse(objectInstruction[2]);
                coordinates[lastElement] = new List<int>()
                {
                    objectX,
                    objectY
                };
                unknowns.Remove(lastElement);
            }
            else if (objectInstruction[0] == "FROM")
            {
                string fromObject = objectInstruction[1];
                if (!coordinates.ContainsKey(fromObject))
                {
                    unknowns.Add(fromObject);
                }
                else
                {
                    List<int> fromCoordinates = coordinates[fromObject];
                    int xTranslate = Int32.Parse(objectInstruction[2]);
                    int yTranslate = Int32.Parse(objectInstruction[3]);
                    List<int> newCoordinates = new()
                    {
                        fromCoordinates[0] + xTranslate,
                        fromCoordinates[1] + yTranslate
                    };
                    coordinates[lastElement] = newCoordinates;
                    unknowns.Remove(lastElement);
                }
            }
            else if (objectInstruction[0] == "BETWEEN")
            {
                string betweenA = objectInstruction[1];
                string betweenB = objectInstruction[2];
                bool bothArePresent = true;
                if (!coordinates.ContainsKey(betweenA))
                {
                    unknowns.Add(betweenA);
                    bothArePresent = false;
                }
                else if (!coordinates.ContainsKey(betweenB))
                {
                    unknowns.Add(betweenB);
                    bothArePresent = false;
                }

                if (!bothArePresent)
                {
                    continue;
                }

                // both are present
                List<int> coordinatesA = coordinates[betweenA];
                List<int> coordinatesB = coordinates[betweenB];
                List<int> betweenCoords = Between(coordinatesA, coordinatesB);
                coordinates[lastElement] = betweenCoords;
                unknowns.Remove(lastElement);
            }
        }

        CPH.SendMessage($"{key} is at: {coordinates[key][0]},{coordinates[key][1]}");
        return true;
    }
}

using System;
using System.IO;
using System.Collections.Generic;
using System.Linq;
using System.Text;

public class CPHInline
{
    private void DisplayDictListStrings(Dictionary<int, HashSet<int>> d)
    {
        CPH.LogInfo("Dictionary 2: ");
        foreach (var element in d)
        {
            // each key
            CPH.LogInfo($"	key: {element.Key}");
            foreach (var f in element.Value)
            {
                CPH.LogInfo($"		value: {f}");
            }
        }
    }

    private Dictionary<int, HashSet<int>> AddingBefore(Dictionary<int, HashSet<int>> nodeConnections, string beforeDash, string afterDash)
    {
        Int32.TryParse(beforeDash, out int beforeDashInt);
        List<string> afterDashStrings = afterDash.Split(',').ToList();
        List<int> afterDashInts = afterDashStrings.Select(int.Parse).ToList();
        if (nodeConnections.ContainsKey(beforeDashInt))
        {
            foreach (int af in afterDashInts)
            {
                nodeConnections[beforeDashInt].Add(af);
            }
        }
        else
        {
            nodeConnections[beforeDashInt] = new HashSet<int>(afterDashInts);
        }

        return nodeConnections;
    }

    private Dictionary<int, HashSet<int>> AddingAfter(Dictionary<int, HashSet<int>> nodeConnections, string beforeDash, string afterDash)
    {
        HashSet<string> afterDashStrings = new HashSet<string>(afterDash.Split(','));
        Int32.TryParse(beforeDash, out int beforeDashInt);
        foreach (string a in afterDashStrings)
        {
            Int32.TryParse(a, out int afterDashInt);
            if (nodeConnections.ContainsKey(afterDashInt))
            {
                nodeConnections[afterDashInt].Add(beforeDashInt);
            }
            else
            {
                HashSet<int> newValue = new();
                newValue.Add(beforeDashInt);
                nodeConnections[afterDashInt] = newValue;
            }
        }

        return nodeConnections;
    }

    public bool Execute()
    {
        string filePath = @"\advent_of_code\2026\06\input.txt";
        // Create the file if it does not exist.
        if (!File.Exists(filePath))
        {
            CPH.SendMessage("oi the file cannot be found lah");
        }

        string contents = File.ReadAllText(filePath);
        contents = contents.Replace("\r", "");
        string[] lines = contents.Split('\n').Where(l => !string.IsNullOrWhiteSpace(l)).ToArray();
        Dictionary<int, HashSet<int>> nodeConnections = new();
        foreach (string line in lines)
        {
            // get the string before dash
            string[] splittedString = line.Split('-');
            string beforeDash = splittedString[0];
            // after dash
            string afterDash = splittedString[1];
            // comma after dash
            // add to nodeConnections
            nodeConnections = AddingBefore(nodeConnections, beforeDash, afterDash);
            nodeConnections = AddingAfter(nodeConnections, beforeDash, afterDash);
        }

        DisplayDictListStrings(nodeConnections);
        // create a list of the keys, sort it by the length of its value
        // record side and corner keys, remove it from node connections
        while (nodeConnections.Count > 1)
        {
            List<int> cornerSideKeys = nodeConnections.Where(kv => kv.Value.Count <= 3).Select(kv => kv.Key).ToList();
            // remove corner and side keys from nodeConnections and remaining keys
            HashSet<int> removed = new HashSet<int>(cornerSideKeys);
            if (cornerSideKeys.Count == 0)
            {
                break;
            }

            foreach (int key in cornerSideKeys)
            {
                nodeConnections.Remove(key);
            }

            foreach (int key in nodeConnections.Keys.ToList())
            {
                nodeConnections[key].ExceptWith(removed);
            }
        }

        if (nodeConnections.Count == 0)
        {
            CPH.SendMessage("Your code is wrong, dumbass");
        }
        else
        {
            int lastKey = nodeConnections.Keys.ToList()[0];
            CPH.SendMessage($"FOUND IT! Centre is {lastKey}");
        }

        return true;
    }
}

using System;
using System.IO;
using System.Collections.Generic;
using System.Linq;
using System.Text;

public class Node
{
}

public class CPHInline
{
    private void DisplayDictListStrings(Dictionary<int, HashSet<int>> d)
    {
        CPH.LogInfo("Dictionary: ");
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

    private void DisplayMap(Dictionary<int, List<int>> map)
    {
        CPH.LogInfo("Map: ");
        foreach (var element in map)
        {
            CPH.LogInfo($"	{element.Key}: ({element.Value[0]}, {element.Value[1]})");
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

    private Dictionary<string, int> MapCoordsToNode(Dictionary<int, List<int>> map)
    {
        Dictionary<string, int> coordsToNodeMap = new();
        foreach (var entry in map)
        {
            coordsToNodeMap[coordsToString(entry.Value)] = entry.Key;
        }

        return coordsToNodeMap;
    }

    private string coordsToString(List<int> coords)
    {
        return String.Join(",", coords.Select(x => x.ToString()));
    }

    private List<int> stringToCoords(string stringCoords)
    {
        return stringCoords.Split(',').Select(x => Int32.Parse(x)).ToList();
    }

    private Dictionary<int, List<int>> MapNodeToCoords(Dictionary<string, int> map)
    {
        Dictionary<int, List<int>> nodeToCoordsMap = new();
        foreach (var entry in map)
        {
            nodeToCoordsMap[entry.Value] = stringToCoords(entry.Key);
        }

        return nodeToCoordsMap;
    }

    private List<int> cornerCoordinates(List<int> corner0, List<int> corner1)
    {
        int cornerX = 0;
        int cornerY = 0;
        if (Math.Abs(corner0[0]) > Math.Abs(corner1[0]))
        {
            cornerX = corner0[0];
        }
        else
        {
            cornerX = corner1[0];
        }

        if (Math.Abs(corner0[1]) > Math.Abs(corner1[1]))
        {
            cornerY = corner0[1];
        }
        else
        {
            cornerY = corner1[1];
        }

        return new List<int>
        {
            cornerX,
            cornerY
        };
    }

    private Dictionary<int, List<int>> FirstLayer(Dictionary<int, List<int>> map, Dictionary<int, HashSet<int>> nodeConnectionsCopy, int core, List<int> layer)
    {
        // first layer
        if (!nodeConnectionsCopy.ContainsKey(core))
            return map;
        List<int> sides = nodeConnectionsCopy[core].ToList();
        if (sides.Count != 4)
        {
            CPH.LogWarn($"Core {core} has {sides.Count} sides, expected 4");
            return map;
        }

        int chosenSide = sides[0];
        List<int> neighbours = new();
        int opposite = 0;
        for (int j = 1; j < sides.Count; j++)
        {
            int otherSide = sides[j];
            HashSet<int> otherSideNeighbours = new HashSet<int>(nodeConnectionsCopy[otherSide].Where(x => x != core));
            bool adjacent = false;
            foreach (int nc in nodeConnectionsCopy[chosenSide])
            {
                if (otherSideNeighbours.Contains(nc))
                {
                    adjacent = true;
                }
            }

            if (adjacent)
            {
                neighbours.Add(otherSide);
            }
            else
            {
                opposite = otherSide;
            }
        }

        if (neighbours.Count != 2)
        {
            foreach (int node in nodeConnectionsCopy[chosenSide])
            {
                CPH.LogInfo($"{node}");
            }

            CPH.LogWarn($"Chosen side {chosenSide} has {neighbours.Count} neighbours, expected 2");
            return map;
        }

        // we have neighbours and opposite
        // top = chosen
        map[chosenSide] = new List<int>
        {
            0,
            1
        };
        map[neighbours[0]] = new List<int>
        {
            -1,
            0
        };
        map[neighbours[1]] = new List<int>
        {
            1,
            0
        };
        map[opposite] = new List<int>
        {
            0,
            -1
        };
        // corners
        List<int> corners = layer.Where(x => !sides.Contains(x)).ToList();
        foreach (int corner in corners)
        {
            // find the 2 sides it correlates with
            List<int> cornerSides = nodeConnectionsCopy[corner].ToList();
            List<List<int>> intersections = new();
            foreach (int cs in cornerSides)
            {
                if (sides.Contains(cs))
                {
                    intersections.Add(map[cs].ToList());
                }
            }

            if (intersections.Count < 2)
            {
                CPH.LogWarn($"Corner {corner} has {intersections.Count} side links, skipping");
                continue;
            }

            // r = max(|x|, |y|)
            map[corner] = cornerCoordinates(intersections[0], intersections[1]);
        }

        return map;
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

        Dictionary<int, HashSet<int>> nodeConnectionsCopy = nodeConnections.ToDictionary(entry => entry.Key, entry => new HashSet<int>(entry.Value));
        List<List<int>> layers = new();
        // record side and corner keys, remove it from node connections
        while (nodeConnections.Count > 1)
        {
            List<int> cornerSideKeys = nodeConnections.Where(kv => kv.Value.Count <= 3).Select(kv => kv.Key).ToList();
            layers.Add(cornerSideKeys);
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
            return false;
        }

        int core = nodeConnections.Keys.ToList()[0]; // THE CENTRE, THE ANSWER TO PART ONE
        // build full grid from inside to out
        layers = layers.AsEnumerable().Reverse().ToList();
        // map
        Dictionary<int, List<int>> map = new();
        map[core] = new List<int>
        {
            0,
            0
        };
        // CPH.LogInfo($"layers count: {layers.Count}");
        // build it out from core
        for (int i = 0; i < layers.Count; i++)
        {
            List<int> layer = layers[i];
            if (i == 0)
            {
                map = FirstLayer(map, nodeConnectionsCopy, core, layer);
            }
            else
            {
                // from the upcoming layer, find the ones that connect to the previous layer directly.
                // If it doesn't, then it's a corner
                List<int> previousLayer = layers[i - 1];
                // iterate through upcoming layer, see their connections, see which ones connect to previous layer.
                // if it doesn't connect, it's an upcomingCorner
                // if previous layer element is connected twice, it's a nearCorner
                // prioritise sides -> nearCorners -> upcomingCorners
                // prevHits : previous layer node -> list of upcoming nodes that hit it
                Dictionary<int, List<int>> prevHits = new();
                foreach (int layerNode in layer) // current / upcoming layer
                {
                    foreach (int prev in previousLayer)
                    {
                        if (nodeConnectionsCopy[layerNode].Contains(prev))
                        {
                            if (prevHits.ContainsKey(prev))
                            {
                                prevHits[prev].Add(layerNode);
                            }
                            else
                            {
                                prevHits[prev] = new List<int>()
                                {
                                    layerNode
                                };
                            }
                        }
                    }
                }

                // 3 are already taken, find the empty space to place the node
                // singlePrevHits : previous layer node -> upcoming node that hit it
                Dictionary<int, int> singlePrevHits = prevHits.Where(i => i.Value.Count == 1).ToDictionary(i => i.Key, i => i.Value[0]);
                foreach (var singleEntry in singlePrevHits)
                {
                    // loop through the <=4 sides that the previous layer node hits, place the node in the empty spot
                    List<int> prevCoords = map[singleEntry.Key];
                    List<List<int>> neighbouringCoords = new()
                    {
                        new()
                        {
                            0,
                            1
                        },
                        new()
                        {
                            0,
                            -1
                        },
                        new()
                        {
                            1,
                            0
                        },
                        new()
                        {
                            -1,
                            0
                        }
                    };
                    var coordsMap = MapCoordsToNode(map); // invert the map: coords -> node
                    foreach (List<int> coordNeighbour in neighbouringCoords)
                    {
                        List<int> newCoords = new()
                        {
                            prevCoords[0] + coordNeighbour[0],
                            prevCoords[1] + coordNeighbour[1]
                        };
                        if (!coordsMap.ContainsKey(coordsToString(newCoords)))
                        {
                            coordsMap[coordsToString(newCoords)] = singleEntry.Value;
                            prevHits.Remove(singleEntry.Key);
                        }
                    }

                    map = MapNodeToCoords(coordsMap); // convert back to original map
                }

                // from upcoming layer, loop , fill in the ring until complete.
                // fill based on two adjacent neighbours.
                List<int> layerCopy = new(layer);
                layerCopy = layerCopy.Where(x => !map.ContainsKey(x)).ToList(); // filter out the ones already filled out
                int j = 0;
                while (layerCopy.Count > 0)
                {
                    if (j >= layerCopy.Count)
                        j = 0;
                    int layerElement = layerCopy[j];
                    // from nodeconnectionscopy, check the neighbouring nodes, check if two those nodes are present in map
                    // based on the two node's coordinates, determine the new coordinate
                    HashSet<int> elementNeighbours = nodeConnectionsCopy[layerElement];
                    List<int> nodeEls = new();
                    foreach (int el in elementNeighbours)
                    {
                        if (map.ContainsKey(el))
                        {
                            nodeEls.Add(el);
                        }
                    }

                    if (nodeEls.Count >= 2)
                    {
                        var coords0 = map[nodeEls[0]];
                        var coords1 = map[nodeEls[1]];
                        var newCornerCoords = cornerCoordinates(coords0, coords1);
                        map[layerElement] = newCornerCoords;
                        layerCopy.Remove(layerElement);
                    }
                    else
                    {
                        j++;
                    }
                }
            }
        }

        // DisplayMap(map); // WE GOT THE MAP
        // ok now let's do translation based on 1's coordinate:
        List<int> oneCoordinates = new()
        {
            47,
            30
        };
        List<int> twoCoordinates = new()
        {
            29,
            59
        };
        List<int> threeCoordinates = new()
        {
            56,
            35
        };
        // translate map
        List<int> currentOneCoordinates = map[1]; // get one's coordinate
        List<int> oneVector = new()
        {
            oneCoordinates[0] - currentOneCoordinates[0],
            oneCoordinates[1] - currentOneCoordinates[1]
        };
        Dictionary<int, List<int>> translatedMap = new();
        foreach (var mapEntry in map)
        {
            translatedMap[mapEntry.Key] = new List<int>()
            {
                mapEntry.Value[0] + oneVector[0],
                mapEntry.Value[1] + oneVector[1]
            };
        }

        DisplayMap(translatedMap);
        // check if 2 and 3 are correct when you translate it
        // oh my god i checked it manually and it's correct
        CPH.SendMessage($"answer: {translatedMap[2026][0]}, {translatedMap[2026][1]}");
        return true;
    }
}

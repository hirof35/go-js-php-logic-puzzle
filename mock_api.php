<?php
// mock_api.php
header('Content-Type: application/json');
header('Access-Control-Allow-Origin: *');

// 本来はMySQLなどのDBから取得するステージマスタデータ
$stages = [
    1 => [
        'stage_id' => 1,
        'name' => 'ステージ1：ベーシックAND',
        'logic_data' => [
            'gate_type' => 'AND',
            'input_1' => 'inputA',
            'input_2' => 'inputB'
        ]
    ],
    2 => [
        'stage_id' => 2,
        'name' => 'ステージ2：オルタナティブOR',
        'logic_data' => [
            'gate_type' => 'OR',
            'input_1' => 'inputA',
            'input_2' => 'inputB'
        ]
    ],
    3 => [
        'stage_id' => 3,
        'name' => 'Stage 3: Invert Line',
        'logic_data' => [
            'gate_type' => 'AND_NOT', // A && !B
            'input_1' => 'inputA',
            'input_2' => 'inputB'
        ]
    ]
];

$stageId = isset($_GET['id']) ? (int)$_GET['id'] : 1;

if (array_key_exists($stageId, $stages)) {
    echo json_encode($stages[$stageId]);
} else {
    http_response_code(404);
    echo json_encode(['error' => 'Stage not found']);
}
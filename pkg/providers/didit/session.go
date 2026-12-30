package didit

import ()

// CreateSession creates a new hosted verification session for a user.
// func (c *Didit) CreateSession(ctx context.Context, req CreateSessionRequest) (*CreateSessionResponse, error) {
// 	if req.WorkflowID == "" {
// 		req.WorkflowID = "" //c.defaultWorkflow
// 	}
// 	if req.WorkflowID == "" {
// 		return nil, errors.New("workflow_id is required")
// 	}

// 	resp, err := c.client.R().
// 		SetContext(ctx).
// 		SetBody(req).
// 		Post("/v3/session/")
// 	if err != nil {
// 		return nil, fmt.Errorf("execute didit session request: %w", err)
// 	}

// 	if resp.IsSuccess() {
// 		var successResp CreateSessionResponse
// 		if err := json.Unmarshal(resp.Body(), &successResp); err != nil {
// 			return nil, fmt.Errorf("decode didit session response: %w", err)
// 		}
// 		return &successResp, nil
// 	}

// 	var apiErr APIError
// 	apiErr.StatusCode = resp.StatusCode()
// 	if err := json.Unmarshal(resp.Body(), &apiErr); err != nil || (apiErr.Message == "" && apiErr.Detail == "") {
// 		apiErr.Message = resp.String()
// 	}

// 	return nil, &apiErr
// }

// // GetDecision retrieves the verification decision and status for an existing session.
// func (c *Didit) GetDecision(ctx context.Context, sessionID string) (*DecisionResponse, error) {
// 	if sessionID == "" {
// 		return nil, errors.New("session_id is required")
// 	}

// 	path := fmt.Sprintf("/v3/session/%s/decision/", sessionID)
// 	resp, err := c.client.R().
// 		SetContext(ctx).
// 		Get(path)
// 	if err != nil {
// 		return nil, fmt.Errorf("execute didit decision request: %w", err)
// 	}

// 	if resp.IsSuccess() {
// 		var decision DecisionResponse
// 		if err := json.Unmarshal(resp.Body(), &decision); err != nil {
// 			return nil, fmt.Errorf("decode didit decision response: %w", err)
// 		}
// 		return &decision, nil
// 	}

// 	var apiErr APIError
// 	apiErr.StatusCode = resp.StatusCode()
// 	if err := json.Unmarshal(resp.Body(), &apiErr); err != nil || (apiErr.Message == "" && apiErr.Detail == "") {
// 		apiErr.Message = resp.String()
// 	}

// 	return nil, &apiErr
// }


# Project Context

## 1. Project Identity

Project: Bouldering Beta Assistant

Purpose:

Build a mobile application that helps boulderers understand climbing routes, read Beta, analyze their climbing technique, and improve their performance.

The application combines computer vision, machine learning, and climbing-specific domain knowledge.

The primary target platform is mobile.

## 2. Product Vision

The application should help climbers answer two questions:

1. How should I climb this route?
2. How can I improve the way I climb?

The application should provide practical, understandable, and actionable information rather than simply presenting raw AI predictions.

## 3. Core Features

### Phase 1: Beta Reading

Priority: MVP

Goal:

Allow users to capture or upload a climbing wall image, detect climbing holds, identify a route based on hold color, and receive a suggested climbing Beta.

#### Expected Workflow

1. User opens the camera or selects an existing wall image.
2. User captures or uploads the image.
3. The system detects visible climbing holds.
4. The system groups detected holds based on estimated color.
5. The user selects a hold color.
6. The system identifies holds belonging to the selected color group.
7. The system attempts to infer a possible climbing sequence.
8. The application visualizes detected holds and the suggested sequence.
9. The user can correct or confirm the detected holds and sequence.

#### Important Requirements

- Default route identification uses holds sharing the same color.
- Users must be able to select another color when needed.
- Detection results must be visually distinguishable.
- Hold coordinates must map correctly to the original image.
- The system must communicate uncertainty.
- Manual correction must be possible.
- Do not assume same-colored holds always belong to one route.
- Do not assume hold detection automatically determines climbing Beta.

#### Beta Interpretation

Beta should eventually explain:

- Suggested hand and foot placements.
- Movement order.
- Possible body positioning.
- Potentially useful climbing techniques.
- Alternative movement sequences when supported by evidence.

The first implementation should focus on identifying holds and producing a visualized, suggested sequence.

Do not attempt to solve every aspect of climbing technique in the MVP.

### Phase 2: Climbing Technique Analysis

Priority: Future phase

Goal:

Analyze a climber's movements and identify potential technique mistakes.

#### Expected Workflow

1. User uploads or records a climbing video.
2. User associates the video with a route when available.
3. AI extracts body pose information.
4. AI tracks movement across video frames.
5. AI identifies relevant movement events.
6. AI evaluates potential technique problems.
7. The application presents observations and improvement suggestions.

#### Potential Analysis Areas

- Body positioning.
- Hip rotation.
- Center of gravity.
- Balance.
- Foot placement.
- Hand placement.
- Flagging.
- Heel hooks.
- Toe hooks.
- Drop knees.
- Dynamic movement.
- Weight transfer.
- Movement efficiency.

These are target capabilities, not confirmed detection capabilities.

Do not claim reliable recognition of a technique until it has been validated.

#### Feedback Requirements

Feedback should:

- Reference observable movement.
- Explain the potential problem.
- Explain why it may affect the climb.
- Suggest a practical correction.
- Identify uncertainty.
- Avoid presenting speculation as fact.

## 4. Target Users

Primary users:

- Beginner boulderers who need help understanding routes.
- Intermediate climbers who want to improve technique.
- Experienced climbers interested in reviewing their movement.

The initial product should prioritize usability and clear feedback over advanced social functionality.

## 5. Product Principles

### Practicality

Every AI feature should provide information that users can actually apply while climbing or training.

### Transparency

Show detected objects, inferred sequences, and uncertainty instead of hiding the AI's reasoning behind a single score.

### User Control

Users should be able to correct detection results and provide feedback.

### Progressive Intelligence

Start with pretrained models and simple algorithms where appropriate.

Introduce custom-trained models when sufficient data and measurable requirements justify them.

### Mobile First

Prioritize camera usability, readable visualizations, and simple interaction in climbing gyms.

## 6. Functional Boundaries

### In Scope: Phase 1

- User authentication.
- Image capture and upload.
- Climbing hold detection.
- Hold color classification.
- Same-color hold grouping.
- Manual color selection.
- Beta sequence inference.
- Beta visualization.
- Saving and reviewing Beta results.

### Out of Scope: Initial MVP

- Full movement recognition.
- Detailed human technique evaluation.
- Personalized training plans.
- Social feeds.
- Climbing competitions.
- Gym management.
- Automatic grade prediction.
- Custom model training infrastructure without validated requirements.

### Phase 2 Scope

- Video analysis.
- Human pose estimation.
- Movement tracking.
- Technique recognition.
- Error detection.
- Improvement recommendations.
- Training history.

## 7. Domain Concepts

### Gym

A physical climbing facility.

### Wall

A climbing surface within a gym.

A wall may contain multiple routes.

### Route

A climbing problem defined by a collection of holds and route metadata.

### Hold

A physical climbing hold detected within an image.

Potential attributes:

- Identifier.
- Image coordinates.
- Bounding box or segmentation mask.
- Estimated color.
- Detection confidence.
- Associated route when confirmed.

### Beta

A suggested sequence of movements used to complete a climbing route.

Beta can have multiple valid variations.

### Analysis

A processing operation performed on a climbing image or video.

An analysis has:

- Input media.
- Processing status.
- Analysis type.
- Structured results.
- Confidence information.
- Creation timestamp.

### Technique Observation

A potential movement issue identified from video analysis.

It should reference the relevant observation or time range when possible.

## 8. AI and Data Considerations

The project should not assume that publicly available models understand climbing-specific concepts.

Generic object detection and pose estimation are starting points.

Climbing-specific understanding will require additional processing, domain rules, validation, and potentially custom training data.

Important challenges:

- Different lighting conditions.
- Hold colors that look similar.
- Shadows and reflections.
- Occluded holds.
- Overlapping holds.
- Multiple routes on the same wall.
- Holds that belong to different routes but share colors.
- Camera perspective and image distortion.
- Climber occlusion during movement.
- Different climbing styles and body proportions.

The system must support uncertain or incomplete detections.

Do not fabricate missing observations.

## 9. Development Roadmap

### Milestone 1: Project Foundation

- Initialize repository structure.
- Set up React Native application.
- Set up Go backend.
- Set up PostgreSQL.
- Establish API contracts.
- Establish Python AI service structure.
- Configure local development environment.

### Milestone 2: Basic Application

- Authentication.
- User profile.
- Basic navigation.
- Media capture and upload.
- Media storage integration.

### Milestone 3: Hold Detection

- Image preprocessing.
- Hold detection.
- Hold color estimation.
- Hold grouping.
- Detection visualization.
- Manual corrections.

### Milestone 4: Beta Generation

- Route hold identification.
- Start and finish hold identification where possible.
- Movement sequence inference.
- Beta visualization.
- Saving and reviewing results.

### Milestone 5: Phase 2 Foundation

- Video upload.
- Video processing pipeline.
- Pose estimation.
- Movement tracking.
- Analysis result structure.

### Milestone 6: Technique Intelligence

- Movement recognition.
- Technique issue identification.
- Improvement recommendations.
- Feedback collection.
- Model evaluation and refinement.

## 10. Current Development Status

Current phase: Planning and project foundation.

Implementation status: Not yet established.

The roadmap is directional. Do not assume a milestone is complete until its implementation has been inspected and verified.

## 11. Product Decisions

- React Native is the mobile application framework.
- Expo is the initial React Native tooling choice.
- Go is the primary backend language.
- Python handles AI and computer vision.
- PostgreSQL is the primary relational database.
- Phase 1 prioritizes hold detection and Beta reading.
- Same-color holds are the default route identification mechanism.
- Phase 2 focuses on human movement errors and improvement.
- AI predictions must expose uncertainty.
- Users should be able to correct AI detection results.
- The initial architecture should avoid unnecessary microservices and infrastructure complexity.

## 12. Open Questions

Do not invent answers to these questions. Raise them when implementation depends on them.

- How will the application distinguish multiple routes sharing the same hold color?
- Will users primarily capture the entire wall or individual wall sections?
- How will users identify start and finish holds?
- Should Beta generation be fully automatic or require user confirmation?
- Which climbing grade systems should be supported?
- Will the initial application support multiple climbing gyms?
- Will users contribute and share Beta with others?
- Which video recording specifications should Phase 2 support?
- What evaluation criteria will determine whether technique feedback is accurate?
- What media retention and privacy policies should apply?

Update this file when product decisions are confirmed.

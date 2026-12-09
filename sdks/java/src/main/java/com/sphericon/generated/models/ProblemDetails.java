package com.sphericon.generated.models;

import com.microsoft.kiota.ApiException;
import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * RFC 7807 Problem Details
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ProblemDetails extends ApiException implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ProblemDetails} and sets the default values.
     */
    public ProblemDetails() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ProblemDetails}
     */
    @jakarta.annotation.Nonnull
    public static ProblemDetails createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ProblemDetails();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the code property value. Why the request was refused, when the client should act on it
     * @return a {@link ProblemCode}
     */
    @jakarta.annotation.Nullable
    public ProblemCode getCode() {
        return this.backingStore.get("code");
    }
    /**
     * Gets the debug property value. Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
     * @return a {@link ProblemDebug}
     */
    @jakarta.annotation.Nullable
    public ProblemDebug getDebug() {
        return this.backingStore.get("debug");
    }
    /**
     * Gets the detail property value. A human-readable explanation specific to this occurrence
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDetail() {
        return this.backingStore.get("detail");
    }
    /**
     * Gets the errors property value. Validation errors grouped by field, each keyed by the field&apos;s path in the request: its keys joined by dots and an array item&apos;s index in brackets (`entries[1].name`)
     * @return a {@link ProblemDetailsErrors}
     */
    @jakarta.annotation.Nullable
    public ProblemDetailsErrors getErrors() {
        return this.backingStore.get("errors");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(14);
        deserializerMap.put("code", (n) -> { this.setCode(n.getEnumValue(ProblemCode::forValue)); });
        deserializerMap.put("debug", (n) -> { this.setDebug(n.getObjectValue(ProblemDebug::createFromDiscriminatorValue)); });
        deserializerMap.put("detail", (n) -> { this.setDetail(n.getStringValue()); });
        deserializerMap.put("errors", (n) -> { this.setErrors(n.getObjectValue(ProblemDetailsErrors::createFromDiscriminatorValue)); });
        deserializerMap.put("fields", (n) -> { this.setFields(n.getObjectValue(ProblemDetailsFields::createFromDiscriminatorValue)); });
        deserializerMap.put("form", (n) -> { this.setForm(n.getStringValue()); });
        deserializerMap.put("instance", (n) -> { this.setInstance(n.getStringValue()); });
        deserializerMap.put("nextRequestAt", (n) -> { this.setNextRequestAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("retryAfter", (n) -> { this.setRetryAfter(n.getIntegerValue()); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getIntegerValue()); });
        deserializerMap.put("title", (n) -> { this.setTitle(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getStringValue()); });
        deserializerMap.put("usedBy", (n) -> { this.setUsedBy(n.getCollectionOfObjectValues(UsedBy::createFromDiscriminatorValue)); });
        deserializerMap.put("workspaces", (n) -> { this.setWorkspaces(n.getCollectionOfObjectValues(SoleOwnedWorkspace::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the fields property value. Field validation errors
     * @return a {@link ProblemDetailsFields}
     */
    @jakarta.annotation.Nullable
    public ProblemDetailsFields getFields() {
        return this.backingStore.get("fields");
    }
    /**
     * Gets the form property value. Form-level validation error
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the instance property value. A URI reference that identifies the specific occurrence
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getInstance() {
        return this.backingStore.get("instance");
    }
    /**
     * The primary error message.
     * @return a {@link String}
     */
    @jakarta.annotation.Nonnull
    @Override
    public String getMessage() {
        return super.getMessage();
    }
    /**
     * Gets the nextRequestAt property value. The address&apos;s next available verification mail request time on a Sign-up or resend refusal (ADR 0223)
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getNextRequestAt() {
        return this.backingStore.get("nextRequestAt");
    }
    /**
     * Gets the retryAfter property value. Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRetryAfter() {
        return this.backingStore.get("retryAfter");
    }
    /**
     * Gets the status property value. HTTP status code
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getStatus() {
        return this.backingStore.get("status");
    }
    /**
     * Gets the title property value. A short, human-readable summary of the problem type
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTitle() {
        return this.backingStore.get("title");
    }
    /**
     * Gets the type property value. A URI reference that identifies the problem type
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the usedBy property value. A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
     * @return a {@link java.util.List<UsedBy>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<UsedBy> getUsedBy() {
        return this.backingStore.get("usedBy");
    }
    /**
     * Gets the workspaces property value. A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule&apos;s
     * @return a {@link java.util.List<SoleOwnedWorkspace>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<SoleOwnedWorkspace> getWorkspaces() {
        return this.backingStore.get("workspaces");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("code", this.getCode());
        writer.writeObjectValue("debug", this.getDebug());
        writer.writeStringValue("detail", this.getDetail());
        writer.writeObjectValue("errors", this.getErrors());
        writer.writeObjectValue("fields", this.getFields());
        writer.writeStringValue("form", this.getForm());
        writer.writeStringValue("instance", this.getInstance());
        writer.writeOffsetDateTimeValue("nextRequestAt", this.getNextRequestAt());
        writer.writeIntegerValue("retryAfter", this.getRetryAfter());
        writer.writeIntegerValue("status", this.getStatus());
        writer.writeStringValue("title", this.getTitle());
        writer.writeStringValue("type", this.getType());
        writer.writeCollectionOfObjectValues("usedBy", this.getUsedBy());
        writer.writeCollectionOfObjectValues("workspaces", this.getWorkspaces());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the code property value. Why the request was refused, when the client should act on it
     * @param value Value to set for the code property.
     */
    public void setCode(@jakarta.annotation.Nullable final ProblemCode value) {
        this.backingStore.set("code", value);
    }
    /**
     * Sets the debug property value. Why a 500 happened, sent only by a development server (`SPHERICON_ENV=development`)
     * @param value Value to set for the debug property.
     */
    public void setDebug(@jakarta.annotation.Nullable final ProblemDebug value) {
        this.backingStore.set("debug", value);
    }
    /**
     * Sets the detail property value. A human-readable explanation specific to this occurrence
     * @param value Value to set for the detail property.
     */
    public void setDetail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("detail", value);
    }
    /**
     * Sets the errors property value. Validation errors grouped by field, each keyed by the field&apos;s path in the request: its keys joined by dots and an array item&apos;s index in brackets (`entries[1].name`)
     * @param value Value to set for the errors property.
     */
    public void setErrors(@jakarta.annotation.Nullable final ProblemDetailsErrors value) {
        this.backingStore.set("errors", value);
    }
    /**
     * Sets the fields property value. Field validation errors
     * @param value Value to set for the fields property.
     */
    public void setFields(@jakarta.annotation.Nullable final ProblemDetailsFields value) {
        this.backingStore.set("fields", value);
    }
    /**
     * Sets the form property value. Form-level validation error
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the instance property value. A URI reference that identifies the specific occurrence
     * @param value Value to set for the instance property.
     */
    public void setInstance(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("instance", value);
    }
    /**
     * Sets the nextRequestAt property value. The address&apos;s next available verification mail request time on a Sign-up or resend refusal (ADR 0223)
     * @param value Value to set for the nextRequestAt property.
     */
    public void setNextRequestAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("nextRequestAt", value);
    }
    /**
     * Sets the retryAfter property value. Seconds to wait before retrying; set on a 429 so a client that only sees the body can show the wait
     * @param value Value to set for the retryAfter property.
     */
    public void setRetryAfter(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("retryAfter", value);
    }
    /**
     * Sets the status property value. HTTP status code
     * @param value Value to set for the status property.
     */
    public void setStatus(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("status", value);
    }
    /**
     * Sets the title property value. A short, human-readable summary of the problem type
     * @param value Value to set for the title property.
     */
    public void setTitle(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("title", value);
    }
    /**
     * Sets the type property value. A URI reference that identifies the problem type
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the usedBy property value. A removal refused because live work still uses the row (a 409, ADR 0049): the rows thatuse it, never empty
     * @param value Value to set for the usedBy property.
     */
    public void setUsedBy(@jakarta.annotation.Nullable final java.util.List<UsedBy> value) {
        this.backingStore.set("usedBy", value);
    }
    /**
     * Sets the workspaces property value. A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule&apos;s
     * @param value Value to set for the workspaces property.
     */
    public void setWorkspaces(@jakarta.annotation.Nullable final java.util.List<SoleOwnedWorkspace> value) {
        this.backingStore.set("workspaces", value);
    }
}

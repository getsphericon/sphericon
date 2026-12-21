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
 * RFC 9457 Problem Details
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
     * Gets the code property value. Why the request was refused: one value of the error catalog, on every problem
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
     * Gets the errors property value. Each field of the request body the problem is about, with why; empty or absent when the problem is about no field
     * @return a {@link java.util.List<FieldProblem>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<FieldProblem> getErrors() {
        return this.backingStore.get("errors");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("code", (n) -> { this.setCode(n.getEnumValue(ProblemCode::forValue)); });
        deserializerMap.put("debug", (n) -> { this.setDebug(n.getObjectValue(ProblemDebug::createFromDiscriminatorValue)); });
        deserializerMap.put("detail", (n) -> { this.setDetail(n.getStringValue()); });
        deserializerMap.put("errors", (n) -> { this.setErrors(n.getCollectionOfObjectValues(FieldProblem::createFromDiscriminatorValue)); });
        deserializerMap.put("instance", (n) -> { this.setInstance(n.getStringValue()); });
        deserializerMap.put("keyRotation", (n) -> { this.setKeyRotation(n.getObjectValue(KeyRotationRefusal::createFromDiscriminatorValue)); });
        deserializerMap.put("nextRequestAt", (n) -> { this.setNextRequestAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("retryAfter", (n) -> { this.setRetryAfter(n.getIntegerValue()); });
        deserializerMap.put("servedVersions", (n) -> { this.setServedVersions(n.getCollectionOfEnumValues(ApiVersion::forValue)); });
        deserializerMap.put("status", (n) -> { this.setStatus(n.getIntegerValue()); });
        deserializerMap.put("title", (n) -> { this.setTitle(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getStringValue()); });
        deserializerMap.put("usedBy", (n) -> { this.setUsedBy(n.getCollectionOfObjectValues(UsedBy::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getStringValue()); });
        deserializerMap.put("workspaces", (n) -> { this.setWorkspaces(n.getCollectionOfObjectValues(SoleOwnedWorkspace::createFromDiscriminatorValue)); });
        return deserializerMap;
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
     * Gets the keyRotation property value. The Key rotation whose overlap refused a new one (a 409, ADR 0344): when it started and until when its previous key is accepted
     * @return a {@link KeyRotationRefusal}
     */
    @jakarta.annotation.Nullable
    public KeyRotationRefusal getKeyRotation() {
        return this.backingStore.get("keyRotation");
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
     * Gets the nextRequestAt property value. When the next request of the kind a 429 refused will be accepted; sent only by the Sign-upaddress wait of a verification mail request (ADR 0223)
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
     * Gets the servedVersions property value. The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`(ADR 0222): what the client can name in `Sphericon-Version` instead
     * @return a {@link java.util.List<ApiVersion>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<ApiVersion> getServedVersions() {
        return this.backingStore.get("servedVersions");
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
     * Gets the via property value. How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getVia() {
        return this.backingStore.get("via");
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
        writer.writeCollectionOfObjectValues("errors", this.getErrors());
        writer.writeStringValue("instance", this.getInstance());
        writer.writeObjectValue("keyRotation", this.getKeyRotation());
        writer.writeOffsetDateTimeValue("nextRequestAt", this.getNextRequestAt());
        writer.writeIntegerValue("retryAfter", this.getRetryAfter());
        writer.writeCollectionOfEnumValues("servedVersions", this.getServedVersions());
        writer.writeIntegerValue("status", this.getStatus());
        writer.writeStringValue("title", this.getTitle());
        writer.writeStringValue("type", this.getType());
        writer.writeCollectionOfObjectValues("usedBy", this.getUsedBy());
        writer.writeStringValue("via", this.getVia());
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
     * Sets the code property value. Why the request was refused: one value of the error catalog, on every problem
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
     * Sets the errors property value. Each field of the request body the problem is about, with why; empty or absent when the problem is about no field
     * @param value Value to set for the errors property.
     */
    public void setErrors(@jakarta.annotation.Nullable final java.util.List<FieldProblem> value) {
        this.backingStore.set("errors", value);
    }
    /**
     * Sets the instance property value. A URI reference that identifies the specific occurrence
     * @param value Value to set for the instance property.
     */
    public void setInstance(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("instance", value);
    }
    /**
     * Sets the keyRotation property value. The Key rotation whose overlap refused a new one (a 409, ADR 0344): when it started and until when its previous key is accepted
     * @param value Value to set for the keyRotation property.
     */
    public void setKeyRotation(@jakarta.annotation.Nullable final KeyRotationRefusal value) {
        this.backingStore.set("keyRotation", value);
    }
    /**
     * Sets the nextRequestAt property value. When the next request of the kind a 429 refused will be accepted; sent only by the Sign-upaddress wait of a verification mail request (ADR 0223)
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
     * Sets the servedVersions property value. The versions of the API this instance serves, oldest first, sent only by `unknown_api_version`(ADR 0222): what the client can name in `Sphericon-Version` instead
     * @param value Value to set for the servedVersions property.
     */
    public void setServedVersions(@jakarta.annotation.Nullable final java.util.List<ApiVersion> value) {
        this.backingStore.set("servedVersions", value);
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
     * Sets the via property value. How the person stopped, sent by `unsubscribe_not_liftable`: the `via` of the opt-out that stands, a value of `OptOutVia` of the consent contracts
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("via", value);
    }
    /**
     * Sets the workspaces property value. A refused User deletion (ADR 0050): the live Workspaces the User is the only Owner of, eachhanded over or deleted first; empty when the refusal is another rule&apos;s
     * @param value Value to set for the workspaces property.
     */
    public void setWorkspaces(@jakarta.annotation.Nullable final java.util.List<SoleOwnedWorkspace> value) {
        this.backingStore.set("workspaces", value);
    }
}

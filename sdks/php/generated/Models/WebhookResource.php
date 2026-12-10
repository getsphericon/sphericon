<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Outbound webhook endpoint. The HMAC signing secret is deliberately absent:it is never returned through the external API (view it in the app).
*/
class WebhookResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookResource {
        return new WebhookResource();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the apiVersion property value. The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
     * @return ApiVersion|null
    */
    public function getApiVersion(): ?ApiVersion {
        $val = $this->getBackingStore()->get('apiVersion');
        if (is_null($val) || $val instanceof ApiVersion) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'apiVersion'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the createdAt property value. Creation timestamp
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the disabledAt property value. When the endpoint was turned off; absent while it is enabled
     * @return DateTime|null
    */
    public function getDisabledAt(): ?DateTime {
        $val = $this->getBackingStore()->get('disabledAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'disabledAt'");
    }

    /**
     * Gets the disabledReason property value. Why the endpoint is off; present exactly when `disabledAt` is
     * @return WebhookDisabledReason|null
    */
    public function getDisabledReason(): ?WebhookDisabledReason {
        $val = $this->getBackingStore()->get('disabledReason');
        if (is_null($val) || $val instanceof WebhookDisabledReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'disabledReason'");
    }

    /**
     * Gets the enabled property value. Whether the endpoint receives deliveries: true while it has no `disabledAt`
     * @return bool|null
    */
    public function getEnabled(): ?bool {
        $val = $this->getBackingStore()->get('enabled');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enabled'");
    }

    /**
     * Gets the eventTypes property value. Event names to receive. An empty filter receives all Workspace Events.`audit.entry`, `needs_attention.opened` and `needs_attention.resolved` are delivered only when named.
     * @return array<string>|null
    */
    public function getEventTypes(): ?array {
        $val = $this->getBackingStore()->get('eventTypes');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventTypes'");
    }

    /**
     * Gets the failure property value. Present while deliveries are failing; cleared by the next 2xx
     * @return WebhookFailure|null
    */
    public function getFailure(): ?WebhookFailure {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || $val instanceof WebhookFailure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failure'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'apiVersion' => fn(ParseNode $n) => $o->setApiVersion($n->getEnumValue(ApiVersion::class)),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'disabledAt' => fn(ParseNode $n) => $o->setDisabledAt($n->getDateTimeValue()),
            'disabledReason' => fn(ParseNode $n) => $o->setDisabledReason($n->getEnumValue(WebhookDisabledReason::class)),
            'enabled' => fn(ParseNode $n) => $o->setEnabled($n->getBooleanValue()),
            'eventTypes' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setEventTypes($val);
            },
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([WebhookFailure::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'revision' => fn(ParseNode $n) => $o->setRevision($n->getIntegerValue()),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
            'url' => fn(ParseNode $n) => $o->setUrl($n->getStringValue()),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
     * @return int|null
    */
    public function getRevision(): ?int {
        $val = $this->getBackingStore()->get('revision');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revision'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Gets the url property value. Destination URL events are POSTed to
     * @return string|null
    */
    public function getUrl(): ?string {
        $val = $this->getBackingStore()->get('url');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'url'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('apiVersion', $this->getApiVersion());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeDateTimeValue('disabledAt', $this->getDisabledAt());
        $writer->writeEnumValue('disabledReason', $this->getDisabledReason());
        $writer->writeBooleanValue('enabled', $this->getEnabled());
        $writer->writeCollectionOfPrimitiveValues('eventTypes', $this->getEventTypes());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeIntegerValue('revision', $this->getRevision());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
        $writer->writeStringValue('url', $this->getUrl());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the apiVersion property value. The version of the API the endpoint was created at and pins (ADR 0222). Each delivery names it inits `Sphericon-Version` header. Only one version exists, so the payload does not depend on it yet:once a second version exists, the payload is shaped by it
     * @param ApiVersion|null $value Value to set for the apiVersion property.
    */
    public function setApiVersion(?ApiVersion $value): void {
        $this->getBackingStore()->set('apiVersion', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the disabledAt property value. When the endpoint was turned off; absent while it is enabled
     * @param DateTime|null $value Value to set for the disabledAt property.
    */
    public function setDisabledAt(?DateTime $value): void {
        $this->getBackingStore()->set('disabledAt', $value);
    }

    /**
     * Sets the disabledReason property value. Why the endpoint is off; present exactly when `disabledAt` is
     * @param WebhookDisabledReason|null $value Value to set for the disabledReason property.
    */
    public function setDisabledReason(?WebhookDisabledReason $value): void {
        $this->getBackingStore()->set('disabledReason', $value);
    }

    /**
     * Sets the enabled property value. Whether the endpoint receives deliveries: true while it has no `disabledAt`
     * @param bool|null $value Value to set for the enabled property.
    */
    public function setEnabled(?bool $value): void {
        $this->getBackingStore()->set('enabled', $value);
    }

    /**
     * Sets the eventTypes property value. Event names to receive. An empty filter receives all Workspace Events.`audit.entry`, `needs_attention.opened` and `needs_attention.resolved` are delivered only when named.
     * @param array<string>|null $value Value to set for the eventTypes property.
    */
    public function setEventTypes(?array $value): void {
        $this->getBackingStore()->set('eventTypes', $value);
    }

    /**
     * Sets the failure property value. Present while deliveries are failing; cleared by the next 2xx
     * @param WebhookFailure|null $value Value to set for the failure property.
    */
    public function setFailure(?WebhookFailure $value): void {
        $this->getBackingStore()->set('failure', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match`
     * @param int|null $value Value to set for the revision property.
    */
    public function setRevision(?int $value): void {
        $this->getBackingStore()->set('revision', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

    /**
     * Sets the url property value. Destination URL events are POSTed to
     * @param string|null $value Value to set for the url property.
    */
    public function setUrl(?string $value): void {
        $this->getBackingStore()->set('url', $value);
    }

}

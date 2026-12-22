<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The Sending source the Telegram user left. Chat and provider stops cover everything.
*/
class TelegramOptOutWebhookScope implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramOptOutWebhookScope and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramOptOutWebhookScope
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramOptOutWebhookScope {
        return new TelegramOptOutWebhookScope();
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
     * Gets the automationId property value. The Automation of an `automation` scope; null on every other kind
     * @return EntityId|null
    */
    public function getAutomationId(): ?EntityId {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(SendingSourceKind::class)),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @return SendingSourceKind|null
    */
    public function getKind(): ?SendingSourceKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof SendingSourceKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the topicId property value. The Topic of a `topic` scope; null on every other kind
     * @return EntityId|null
    */
    public function getTopicId(): ?EntityId {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('topicId', $this->getTopicId());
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
     * Sets the automationId property value. The Automation of an `automation` scope; null on every other kind
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
     * @param SendingSourceKind|null $value Value to set for the kind property.
    */
    public function setKind(?SendingSourceKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the topicId property value. The Topic of a `topic` scope; null on every other kind
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

}

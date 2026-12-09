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
 * Result of a segment preview
*/
class PreviewSegmentResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PreviewSegmentResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PreviewSegmentResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PreviewSegmentResult {
        return new PreviewSegmentResult();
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
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the count property value. Number of contacts matching the condition, before Suppression and Unsubscribe
     * @return int|null
    */
    public function getCount(): ?int {
        $val = $this->getBackingStore()->get('count');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'count'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'count' => fn(ParseNode $n) => $o->setCount($n->getIntegerValue()),
            'recipients' => fn(ParseNode $n) => $o->setRecipients($n->getIntegerValue()),
            'unknownEngagement' => fn(ParseNode $n) => $o->setUnknownEngagement($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the recipients property value. Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
     * @return int|null
    */
    public function getRecipients(): ?int {
        $val = $this->getBackingStore()->get('recipients');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipients'");
    }

    /**
     * Gets the unknownEngagement property value. Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace's default). They match neither the test nor its negation.
     * @return int|null
    */
    public function getUnknownEngagement(): ?int {
        $val = $this->getBackingStore()->get('unknownEngagement');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unknownEngagement'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('count', $this->getCount());
        $writer->writeIntegerValue('recipients', $this->getRecipients());
        $writer->writeIntegerValue('unknownEngagement', $this->getUnknownEngagement());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the count property value. Number of contacts matching the condition, before Suppression and Unsubscribe
     * @param int|null $value Value to set for the count property.
    */
    public function setCount(?int $value): void {
        $this->getBackingStore()->set('count', $value);
    }

    /**
     * Sets the recipients property value. Number of matching contacts a Broadcast on the asked Channel would take now: those with aDestination on it that is neither suppressed nor unsubscribed (on Telegram, an eligible Bindingon the routed Integration). The figure Schedule answers too. Absent unless a channel was given.
     * @param int|null $value Value to set for the recipients property.
    */
    public function setRecipients(?int $value): void {
        $this->getBackingStore()->set('recipients', $value);
    }

    /**
     * Sets the unknownEngagement property value. Number of contacts the condition leaves out because their engagement is unknown: it counts theiropens or clicks, and their Destination on that Channel is not tracked now (its Engagementtracking consent, else the Workspace's default). They match neither the test nor its negation.
     * @param int|null $value Value to set for the unknownEngagement property.
    */
    public function setUnknownEngagement(?int $value): void {
        $this->getBackingStore()->set('unknownEngagement', $value);
    }

}
